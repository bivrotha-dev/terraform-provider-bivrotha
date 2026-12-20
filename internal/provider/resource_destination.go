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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/float64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// POST/GET /destinations, PATCH (partial, config merged key by key)/PUT/DELETE /destinations/{id}.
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
	// AcceptTestEvents also delivers test events; RequirePurposes and Regions are per-destination consent;
	// the delivery_* attributes are the batch size, request rate and ordering (IN-20, IN-22, IN-26).
	AcceptTestEvents  types.Bool    `tfsdk:"accept_test_events"`
	RequirePurposes   types.Set     `tfsdk:"require_purposes"`
	Regions           types.Set     `tfsdk:"regions"`
	DeliveryMaxBatch  types.Int64   `tfsdk:"delivery_max_batch"`
	DeliveryMaxPerSec types.Float64 `tfsdk:"delivery_max_per_second"`
	DeliveryOrdering  types.String  `tfsdk:"delivery_ordering"`
	// OnErasure (CS-48): forward | none, whether an erasure or restriction of a person is forwarded.
	OnErasure types.String `tfsdk:"on_erasure"`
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
				Description: "Connector settings, as strings (a number for an integer key is written as text: `\"123456\"`). The API shows a public key in clear and a secret only as a SHA-256 digest, so drift is detected by digest. An update sends only the keys that changed and removes a key you dropped."},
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
			"on_erasure": schema.StringAttribute{Optional: true, Computed: true,
				// No static default: a new destination gets the API default (`forward`), an existing one keeps what it reads back
				// (destinations from before the setting existed read back `none` until it is turned on).
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
				Description:   "Whether an erasure or restriction of a person is forwarded to this destination: `forward` (the vendor's deletion call, or a `subject_erased` / `subject_suppressed` event) or `none` (listed in the request's evidence as not called). Unset: `forward` for a new destination; an existing one keeps its current value."},
			"max_attempts": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(33),
				Description: "Failed attempts before a delivery is dead-lettered (1 to 64). Waits grow from 10 s to 1 h, so the default spans about 24 h."},
			"accept_test_events": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				Description: "Also receive test events (`X-Bivrotha-Test`). An ads destination then needs the vendor's test code in `config` (`test_event_code`, `test_id` or `validate_only`)."},
			"require_purposes": schema.SetAttribute{Optional: true, ElementType: types.StringType,
				Description: "Purposes the person must hold besides the destination's own, e.g. `personalization`; unset = the destination's own purpose only."},
			"regions": schema.SetAttribute{Optional: true, ElementType: types.StringType,
				Description: "Only people in these regions (`DE`, `US-CA`, `EU`, `EEA`, `UK`); unset = everywhere."},
			"delivery_max_batch": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(1),
				Description: "Events per request, at most the catalog entry's `limits.maxBatch` (default 1: one event per request)."},
			"delivery_max_per_second": schema.Float64Attribute{Optional: true,
				Description: "Requests per second the destination is sent at most; unset = no limit."},
			"delivery_ordering": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("none"),
				Description: "`none` or `per_subject` (one person's events oldest first; trades throughput)."},
			"max_age_hours": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(24),
				Description: "Hours a delivery is retried after it was queued (1 to 168)."},
			"group_id": schema.StringAttribute{Optional: true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Description:   "Make it a destination of this group: it receives only events of the group (or of its members, see `group_match`). Unset = the whole organization. The group cannot change, so changing it replaces the destination."},
			"group_match": schema.StringAttribute{Optional: true, Computed: true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace(), stringplanmodifier.UseStateForUnknown()},
				Description:   "With `group_id`: `event` (the event names the group), `member` (the profile is a member of the group) or `either` (default)."},
			"failing_after": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(20),
				Description: "Failed batches in a row after which the destination's health is `failing` (1 to 10000). Unset: 20; removing it resets the threshold to 20."},
			"pause_after": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(200),
				Description: "Failed batches in a row after which the destination is paused and holds its events for up to 72 hours (0 never pauses; at least failing_after). Unset: 200; removing it resets the threshold to 200. Warehouse and streaming destinations never pause."},
			"degraded_rate": schema.Float64Attribute{Optional: true, Computed: true, Default: float64default.StaticFloat64(0.05),
				Description: "Share of the last hour's delivery attempts that failed from which the health is `degraded` (above 0, at most 1). Unset: 0.05; removing it resets the threshold to 0.05."},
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
	if o, ok := row["onErasure"].(string); ok {
		m.OnErasure = types.StringValue(o)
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
	m.fillConsentAndDelivery(ctx, row)
	live, ok := liveDigests(row)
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

// liveDigests is a digest per config key: the API's own for a secret, and one made here from the clear
// value of a public key (a read shows those in `settings`, IN-19).
func liveDigests(row map[string]any) (map[string]any, bool) {
	cfg, ok := row["config"].(map[string]any)
	if !ok {
		return nil, false
	}
	out := make(map[string]any, len(cfg))
	for k, v := range cfg {
		out[k] = v
	}
	if settings, ok := row["settings"].(map[string]any); ok {
		for k, v := range settings {
			if s, ok := v.(string); ok {
				out[k] = sha(s)
			}
		}
	}
	return out, true
}

// fillConsentAndDelivery reads accept_test_events, require_purposes, regions and the delivery_*
// attributes back; an empty list stays unset when the configuration left it unset.
func (m *destinationModel) fillConsentAndDelivery(ctx context.Context, row map[string]any) {
	if b, ok := row["acceptTestEvents"].(bool); ok {
		m.AcceptTestEvents = types.BoolValue(b)
	}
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
	m.RequirePurposes, m.Regions = list("requirePurposes", m.RequirePurposes), list("regions", m.Regions)
	d, ok := row["delivery"].(map[string]any)
	if !ok {
		return
	}
	if n, ok := d["maxBatch"].(float64); ok {
		m.DeliveryMaxBatch = types.Int64Value(int64(n))
	}
	if o, ok := d["ordering"].(string); ok {
		m.DeliveryOrdering = types.StringValue(o)
	}
	if n, ok := d["maxPerSecond"].(float64); ok && n > 0 {
		m.DeliveryMaxPerSec = types.Float64Value(n)
	} else {
		m.DeliveryMaxPerSec = types.Float64Null()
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
	if !m.OnErasure.IsNull() && !m.OnErasure.IsUnknown() {
		b["onErasure"] = m.OnErasure.ValueString()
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
	if !m.AcceptTestEvents.IsNull() && !m.AcceptTestEvents.IsUnknown() {
		b["acceptTestEvents"] = m.AcceptTestEvents.ValueBool()
	}
	// always sent, empty included, so a create and an update both end with exactly what the file says
	for key, set := range map[string]types.Set{"requirePurposes": m.RequirePurposes, "regions": m.Regions} {
		vals := []string{}
		set.ElementsAs(ctx, &vals, false)
		sort.Strings(vals)
		b[key] = vals
	}
	delivery := map[string]any{}
	if !m.DeliveryMaxBatch.IsNull() && !m.DeliveryMaxBatch.IsUnknown() {
		delivery["maxBatch"] = m.DeliveryMaxBatch.ValueInt64()
	}
	delivery["maxPerSecond"] = 0.0 // unset = no limit; sent so that dropping the limit lifts it
	if !m.DeliveryMaxPerSec.IsNull() && !m.DeliveryMaxPerSec.IsUnknown() {
		delivery["maxPerSecond"] = m.DeliveryMaxPerSec.ValueFloat64()
	}
	if !m.DeliveryOrdering.IsNull() && !m.DeliveryOrdering.IsUnknown() {
		delivery["ordering"] = m.DeliveryOrdering.ValueString()
	}
	b["delivery"] = delivery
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

// patchBody turns a full body into a PATCH (IN-19): `config` carries only the keys whose value changed and a
// null for a key the file no longer has, so a secret that did not change is not sent again; a scope
// the file leaves out is cleared (an empty list, a null filter), as a PUT did. catalogId is immutable.
func patchBody(ctx context.Context, body map[string]any, was, now types.Map) map[string]any {
	out := map[string]any{}
	for k, v := range body {
		if k != "catalogId" && k != "groupId" && k != "groupMatch" { // a PATCH never changes the group
			out[k] = v
		}
	}
	for _, k := range []string{"propertyIds", "environments"} {
		if _, ok := out[k]; !ok {
			out[k] = []string{}
		}
	}
	if _, ok := out["filter"]; !ok {
		out["filter"] = nil
	}
	old, cur := map[string]string{}, map[string]string{}
	was.ElementsAs(ctx, &old, false)
	now.ElementsAs(ctx, &cur, false)
	cfg := map[string]any{}
	for k, v := range cur {
		if o, ok := old[k]; !ok || o != v {
			cfg[k] = v
		}
	}
	for k := range old {
		if _, ok := cur[k]; !ok {
			cfg[k] = nil
		}
	}
	if len(cfg) > 0 {
		out["config"] = cfg
	} else {
		delete(out, "config")
	}
	return out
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
	if !resp.Diagnostics.HasError() {
		r.markOne(ctx, &resp.Diagnostics, "destinations", m.Name.ValueString(), m.ID.ValueString())
	}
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
	if err := r.c.Do(ctx, http.MethodPatch, "destinations/"+id, nil, patchBody(ctx, body, st.Config, m.Config), &row); err != nil {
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
	if !resp.Diagnostics.HasError() {
		// a rename moves the row: release the old name first, or it stays locked for good
		if st.Name.ValueString() != m.Name.ValueString() {
			r.releaseOne(ctx, &resp.Diagnostics, "destinations", st.Name.ValueString())
		}
		r.markOne(ctx, &resp.Diagnostics, "destinations", m.Name.ValueString(), m.ID.ValueString())
	}
}

func (r *destinationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m destinationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if err := r.c.Do(ctx, http.MethodDelete, "destinations/"+m.ID.ValueString(), nil, nil, nil); err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Delete destination failed", err.Error())
	}
	if !resp.Diagnostics.HasError() {
		r.releaseOne(ctx, &resp.Diagnostics, "destinations", m.Name.ValueString())
	}
}

func (r *destinationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
