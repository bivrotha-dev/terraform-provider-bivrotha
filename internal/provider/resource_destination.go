package provider

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/float64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// POST/GET /destinations, PUT/PATCH(enabled)/DELETE /destinations/{id}.
type destinationResource struct{ base }

type destinationModel struct {
	ID        types.String `tfsdk:"id"`
	CatalogID types.String `tfsdk:"catalog_id"`
	Name      types.String `tfsdk:"name"`
	Config    types.Map    `tfsdk:"config"`
	Enabled   types.Bool   `tfsdk:"enabled"`
	// Scope: events outside it are logged `filtered`. Empty or unset = every property / environment / event.
	PropertyIDs  types.Set    `tfsdk:"property_ids"`
	Environments types.Set    `tfsdk:"environments"`
	Filter       types.String `tfsdk:"filter"`
	// CaptureBodies: off | failed | all, how long-lived request and reply bodies are kept (7 days).
	CaptureBodies types.String `tfsdk:"capture_bodies"`
	// DashboardURL (OP-33): where the destination is in the dashboard.
	DashboardURL types.String `tfsdk:"dashboard_url"`
	// MaxAttempts and MaxAgeHours bound the retries of one delivery (defaults 33 and 24).
	MaxAttempts types.Int64 `tfsdk:"max_attempts"`
	MaxAgeHours types.Int64 `tfsdk:"max_age_hours"`
	// GroupID: the group the destination belongs to; it receives only that group's events. Fixed once created.
	GroupID    types.String `tfsdk:"group_id"`
	GroupMatch types.String `tfsdk:"group_match"`
	// Health thresholds (IN-17) and the health the delivery worker keeps, read only.
	FailingAfter types.Int64   `tfsdk:"failing_after"`
	PauseAfter   types.Int64   `tfsdk:"pause_after"`
	DegradedRate types.Float64 `tfsdk:"degraded_rate"`
	Health       types.String  `tfsdk:"health"`
}

func newDestinationResource() resource.Resource { return &destinationResource{} }

func (r *destinationResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_destination"
}

func (r *destinationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A delivery destination from the integrations catalog.",
		Attributes: map[string]schema.Attribute{
			"id":            computedStr("Destination id."),
			"dashboard_url": dashboardURLAttr(),
			"catalog_id":    schema.StringAttribute{Required: true, Description: "Catalog entry id, e.g. `webhook`."},
			"name":          schema.StringAttribute{Required: true, Description: "Display name."},
			"config": schema.MapAttribute{Required: true, Sensitive: true, ElementType: types.StringType,
				Description: "Connector settings. The API only exposes per-key SHA-256 digests, so drift is detected by digest."},
			"enabled": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true), Description: "Whether delivery is on."},
			"property_ids": schema.SetAttribute{Optional: true, ElementType: types.StringType,
				Description: "Only events of these properties (ids of the organization) are delivered; unset = every property."},
			"environments": schema.SetAttribute{Optional: true, ElementType: types.StringType,
				Description: "Only events of properties in these environments (`dev`, `staging`, `prod`) are delivered; unset = every environment."},
			"filter": schema.StringAttribute{Optional: true,
				Description: "A condition over the event as JSON (`{\"all\":[{\"path\":\"attributes.total\",\"gt\":0}]}`): `path` with eq, ne, exists, absent, gt, lt, in or contains; `not`, `all`, `any`; `audience`. Paths read name, property_id, subject, attributes, context and traits. Unset = every event."},
			"capture_bodies": schema.StringAttribute{Optional: true, Computed: true,
				// No static default: a new destination gets the API default (`failed`), an existing one keeps what it reads back.
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Description:   "Keep the redacted request and reply of deliveries for 7 days: `off`, `failed` (batches that failed or will be retried) or `all`. Unset: `failed` for a new destination; an existing one keeps its current value."},
			"max_attempts": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(33),
				Description: "Failed attempts before a delivery is dead-lettered (1 to 64). Waits grow from 10 s to 1 h, so the default spans about 24 h."},
			"max_age_hours": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(24),
				Description: "Hours a delivery is retried after it was queued (1 to 168)."},
			"group_id": schema.StringAttribute{Optional: true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "Make it a destination of this group: it receives only events of the group (or of its members, see `group_match`). Unset = the whole organization. The group cannot change, so changing it replaces the destination."},
			"group_match": schema.StringAttribute{Optional: true, Computed: true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace(), stringplanmodifier.UseStateForUnknown()},
				Description:   "With `group_id`: `event` (the event names the group), `member` (the profile is a member of the group) or `either` (default)."},
			"failing_after": schema.Int64Attribute{Optional: true, Computed: true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
				Description:   "Failed batches in a row after which the destination's health is `failing` (1 to 10000). Unset: 20 for a new destination; an existing one keeps its current value."},
			"pause_after": schema.Int64Attribute{Optional: true, Computed: true,
				PlanModifiers: []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
				Description:   "Failed batches in a row after which the destination is paused and holds its events for up to 72 hours (0 never pauses; at least failing_after). Unset: 200 for a new destination. Warehouse and streaming destinations never pause."},
			"degraded_rate": schema.Float64Attribute{Optional: true, Computed: true,
				PlanModifiers: []planmodifier.Float64{float64planmodifier.UseStateForUnknown()},
				Description:   "Share of the last hour's delivery attempts that failed from which the health is `degraded` (above 0, at most 1). Unset: 0.05 for a new destination."},
			"health": schema.StringAttribute{Computed: true,
				Description: "Health the delivery worker keeps: `ok`, `degraded`, `failing`, `needs_reauth` or `paused`. Read only and refreshed on every read: it is not kept across plans because an update can resume the destination and change it. POST /destinations/{id}/resume (resume_destination in MCP, `bivrotha destinations resume`) resumes a paused one, and so does replacing its config."},
		},
	}
}

// sameCatalogID is the catalog id to keep in state: the configured one when it is an alias of the
// canonical id the API answered (`x` for `crm.x`, `suite.x` for `envelope.x`), so
// Terraform does not see a different value than the one in the file; otherwise the canonical id.
func sameCatalogID(configured types.String, canonical types.String) types.String {
	c, id := strings.ToLower(strings.TrimSpace(configured.ValueString())), canonical.ValueString()
	_, bare, _ := strings.Cut(id, ".")
	if c != "" && (c == id || c == bare || (strings.HasPrefix(id, "envelope.") && c == "suite."+bare)) {
		return configured
	}
	return canonical
}

func sha(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }

func (m *destinationModel) fill(ctx context.Context, row map[string]any) {
	m.ID, m.Name = str(row, "id"), str(row, "name")
	m.DashboardURL = dashboardURL(m.DashboardURL, row)
	m.CatalogID = sameCatalogID(m.CatalogID, str(row, "catalogId"))
	if e, ok := row["enabled"].(bool); ok {
		m.Enabled = types.BoolValue(e)
	}
	m.fillScope(ctx, row)
	if c, ok := row["captureBodies"].(string); ok {
		m.CaptureBodies = types.StringValue(c)
	}
	if n, ok := row["maxAttempts"].(float64); ok {
		m.MaxAttempts = types.Int64Value(int64(n))
	}
	if n, ok := row["maxAgeHours"].(float64); ok {
		m.MaxAgeHours = types.Int64Value(int64(n))
	}
	if g, ok := row["groupId"].(string); ok && g != "" {
		m.GroupID = types.StringValue(g)
	} else {
		m.GroupID = types.StringNull()
	}
	if g, ok := row["groupMatch"].(string); ok && g != "" {
		m.GroupMatch = types.StringValue(g)
	} else if m.GroupMatch.IsUnknown() {
		m.GroupMatch = types.StringNull()
	}
	m.fillHealth(row)
	live, ok := row["config"].(map[string]any)
	if !ok {
		return
	}
	cur := map[string]string{}
	m.Config.ElementsAs(ctx, &cur, false)
	same := len(cur) == len(live)
	for k, v := range cur {
		same = same && fmt.Sprint(live[k]) == sha(v)
	}
	if !same { // surface drift: the digests can never equal the configured values
		digests := map[string]string{}
		for k, v := range live {
			digests[k] = fmt.Sprint(v)
		}
		m.Config, _ = types.MapValueFrom(ctx, types.StringType, digests)
	}
}

// fillHealth reads the thresholds and the state back from `health`; a row without it leaves them null.
func (m *destinationModel) fillHealth(row map[string]any) {
	h, _ := row["health"].(map[string]any)
	m.Health = types.StringNull()
	if s, ok := h["state"].(string); ok {
		m.Health = types.StringValue(s)
	}
	if n, ok := h["failingAfter"].(float64); ok {
		m.FailingAfter = types.Int64Value(int64(n))
	}
	if n, ok := h["pauseAfter"].(float64); ok {
		m.PauseAfter = types.Int64Value(int64(n))
	}
	if n, ok := h["degradedRate"].(float64); ok {
		m.DegradedRate = types.Float64Value(n)
	}
	for _, u := range []*types.Int64{&m.FailingAfter, &m.PauseAfter} {
		if u.IsUnknown() {
			*u = types.Int64Null()
		}
	}
	if m.DegradedRate.IsUnknown() {
		m.DegradedRate = types.Float64Null()
	}
}

func (m *destinationModel) body(ctx context.Context) (map[string]any, error) {
	cfg := map[string]string{}
	m.Config.ElementsAs(ctx, &cfg, false)
	b := map[string]any{"catalogId": m.CatalogID.ValueString(), "name": m.Name.ValueString(), "config": cfg}
	for key, set := range map[string]types.Set{"propertyIds": m.PropertyIDs, "environments": m.Environments} {
		var vals []string
		set.ElementsAs(ctx, &vals, false)
		if len(vals) > 0 {
			sort.Strings(vals)
			b[key] = vals
		}
	}
	if f := strings.TrimSpace(m.Filter.ValueString()); f != "" {
		var cond map[string]any
		if err := json.Unmarshal([]byte(f), &cond); err != nil {
			return nil, fmt.Errorf("filter must be a JSON object: %w", err)
		}
		b["filter"] = cond
	}
	if !m.CaptureBodies.IsNull() && !m.CaptureBodies.IsUnknown() {
		b["captureBodies"] = m.CaptureBodies.ValueString()
	}
	if !m.MaxAttempts.IsNull() && !m.MaxAttempts.IsUnknown() {
		b["maxAttempts"] = m.MaxAttempts.ValueInt64()
	}
	if !m.MaxAgeHours.IsNull() && !m.MaxAgeHours.IsUnknown() {
		b["maxAgeHours"] = m.MaxAgeHours.ValueInt64()
	}
	if !m.GroupID.IsNull() && !m.GroupID.IsUnknown() {
		b["groupId"] = m.GroupID.ValueString()
		if !m.GroupMatch.IsNull() && !m.GroupMatch.IsUnknown() {
			b["groupMatch"] = m.GroupMatch.ValueString()
		}
	}
	health := map[string]any{}
	if !m.FailingAfter.IsNull() && !m.FailingAfter.IsUnknown() {
		health["failingAfter"] = m.FailingAfter.ValueInt64()
	}
	if !m.PauseAfter.IsNull() && !m.PauseAfter.IsUnknown() {
		health["pauseAfter"] = m.PauseAfter.ValueInt64()
	}
	if !m.DegradedRate.IsNull() && !m.DegradedRate.IsUnknown() {
		health["degradedRate"] = m.DegradedRate.ValueFloat64()
	}
	if len(health) > 0 {
		b["health"] = health
	}
	return b, nil
}

// fillScope reads property_ids, environments and filter back. An empty list stays unset when the
// configuration left it unset, and a filter that means the same JSON keeps the configured text.
func (m *destinationModel) fillScope(ctx context.Context, row map[string]any) {
	list := func(key string, cur types.Set) types.Set {
		var vals []string
		if a, ok := row[key].([]any); ok {
			for _, v := range a {
				vals = append(vals, fmt.Sprint(v))
			}
		}
		if len(vals) == 0 && cur.IsNull() {
			return cur
		}
		set, _ := types.SetValueFrom(ctx, types.StringType, vals)
		return set
	}
	m.PropertyIDs, m.Environments = list("propertyIds", m.PropertyIDs), list("environments", m.Environments)
	live, ok := row["filter"].(map[string]any)
	if !ok {
		m.Filter = types.StringNull()
		return
	}
	var cur map[string]any
	if json.Unmarshal([]byte(m.Filter.ValueString()), &cur) == nil && reflect.DeepEqual(cur, live) {
		return
	}
	b, _ := json.Marshal(live)
	m.Filter = types.StringValue(string(b))
}

func (r *destinationResource) setEnabled(ctx context.Context, id string, on bool) (map[string]any, error) {
	var row map[string]any
	err := r.c.Do(ctx, http.MethodPatch, "destinations/"+id, nil, map[string]any{"enabled": on}, &row)
	return row, err
}

func (r *destinationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m destinationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body, err := m.body(ctx)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("filter"), "Invalid filter", err.Error())
		return
	}
	var row map[string]any
	if err := r.c.Do(ctx, http.MethodPost, "destinations", nil, body, &row); err != nil {
		resp.Diagnostics.AddError("Create destination failed", err.Error())
		return
	}
	want := m.Enabled
	m.fill(ctx, row)
	if e, ok := row["enabled"].(bool); ok && e != want.ValueBool() {
		if _, err := r.setEnabled(ctx, m.ID.ValueString(), want.ValueBool()); err != nil {
			resp.Diagnostics.AddError("Set destination enabled failed", err.Error())
		}
	}
	m.Enabled = want
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *destinationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m destinationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	row, err := r.c.find(ctx, "destinations", "id", m.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read destination failed", err.Error())
		return
	}
	if row == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	m.fill(ctx, row)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *destinationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m, st destinationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := st.ID.ValueString()
	body, err := m.body(ctx)
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("filter"), "Invalid filter", err.Error())
		return
	}
	var row map[string]any
	if err := r.c.Do(ctx, http.MethodPut, "destinations/"+id, nil, body, &row); err != nil {
		resp.Diagnostics.AddError("Update destination failed", err.Error())
		return
	}
	m.fillHealth(row)
	if !m.Enabled.Equal(st.Enabled) {
		if _, err := r.setEnabled(ctx, id, m.Enabled.ValueBool()); err != nil {
			resp.Diagnostics.AddError("Set destination enabled failed", err.Error())
			return
		}
	}
	m.ID = st.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *destinationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m destinationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if err := r.c.Do(ctx, http.MethodDelete, "destinations/"+m.ID.ValueString(), nil, nil, nil); err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Delete destination failed", err.Error())
	}
}

func (r *destinationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
