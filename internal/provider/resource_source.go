package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// A source is something that sends events: a backend with a write key (kind server) or one shipped
// client with a public key of its own (kind public). POST/GET /sources, PUT/DELETE /sources/{id}
// (delete revokes its keys). The controls the edge enforces (paused, allowed_events, schema_mode,
// rate_per_second, daily_budget, allowed_ips, test_mode, skew_correction; EV-71) are written with a PUT
// after the create, because POST takes none.
type sourceResource struct{ base }

type sourceModel struct {
	ID         types.String `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	PropertyID types.String `tfsdk:"property_id"`
	Tags       types.Set    `tfsdk:"tags"`
	Prefix     types.String `tfsdk:"prefix"`
	WriteKey   types.String `tfsdk:"write_key"`
	Kind       types.String `tfsdk:"kind"`
	Origins    types.Set    `tfsdk:"allowed_origins"`
	AppIDs     types.Set    `tfsdk:"app_ids"`
	PublicKey  types.String `tfsdk:"public_key"`
	// DashboardURL (OP-33): where the source is in the dashboard.
	DashboardURL types.String `tfsdk:"dashboard_url"`

	Paused         types.Bool   `tfsdk:"paused"`
	AllowedEvents  types.Set    `tfsdk:"allowed_events"`
	SchemaMode     types.String `tfsdk:"schema_mode"`
	RatePerSecond  types.Int64  `tfsdk:"rate_per_second"`
	DailyBudget    types.Int64  `tfsdk:"daily_budget"`
	AllowedIPs     types.Set    `tfsdk:"allowed_ips"`
	TestMode       types.Bool   `tfsdk:"test_mode"`
	SkewCorrection types.Bool   `tfsdk:"skew_correction"`
}

func newSourceResource() resource.Resource { return &sourceResource{} }

func (r *sourceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_source"
}

func (r *sourceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	wk := computedStr("The write key secret. Returned only at creation, so it is empty after import.")
	wk.Sensitive = true
	kind := computedStr("server (default): a backend with a write key. public: one shipped client with a public key of its own; needs property_id. Immutable.")
	kind.Optional = true
	kind.PlanModifiers = append(kind.PlanModifiers, replaceStr()...)
	resp.Schema = schema.Schema{
		Description: "An event source: a backend with a write key, or one shipped client with a public key of its own. Destroy revokes its keys.",
		Attributes: map[string]schema.Attribute{
			"id":            computedStr("Source id."),
			"dashboard_url": dashboardURLAttr(),
			"kind":          kind,
			"allowed_origins": schema.SetAttribute{Optional: true, ElementType: types.StringType,
				Description: "Public sources: domains or whole origins the key may be used from. Empty: the property's domains."},
			"app_ids": schema.SetAttribute{Optional: true, ElementType: types.StringType,
				Description: "Public sources: bundle ids, package names or extension ids accepted in X-Bivrotha-App."},
			"public_key":  computedStr("Public sources: the key the client ships with."),
			"name":        schema.StringAttribute{Required: true, Description: "Source name. Renaming keeps the source id, so counters and history follow it."},
			"property_id": schema.StringAttribute{Optional: true, Description: "Property the key is bound to."},
			"tags":        schema.SetAttribute{Optional: true, ElementType: types.StringType, Description: "Tags."},
			"prefix":      computedStr("Public key prefix."),
			"write_key":   wk,
			"paused": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				Description: "true: the edge refuses every write of the source with 403 source_paused."},
			"allowed_events": schema.SetAttribute{Optional: true, ElementType: types.StringType,
				Description: "Event names the source may send: exact names or a prefix ending in * (invoice_*). identify, traits and group count as names. Empty: every event."},
			"schema_mode": schema.StringAttribute{Optional: true,
				Description: "Schema mode of the property's event policy for this source's events: off, warn, quarantine or reject. Unset: the property's."},
			"rate_per_second": schema.Int64Attribute{Optional: true,
				Description: "Requests per second the source may send (429 rate_limited with scope source). Unset: only the property's limits."},
			"daily_budget": schema.Int64Attribute{Optional: true,
				Description: "Events per UTC day over all event names. Unset: no budget."},
			"allowed_ips": schema.SetAttribute{Optional: true, ElementType: types.StringType,
				Description: "Server sources: addresses or CIDRs the key may be used from (others get 403 ip_not_allowed). Empty: any."},
			"test_mode": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				Description: "true: the source's events go to the test lane (kept for the debugger, never delivered)."},
			"skew_correction": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true),
				Description: "false: the edge ignores sentAt for this source."},
		},
	}
}

func (m *sourceModel) fill(ctx context.Context, row map[string]any) {
	m.ID, m.Name, m.PropertyID, m.Prefix = str(row, "id"), str(row, "name"), str(row, "propertyId"), str(row, "prefix")
	m.Kind, m.PublicKey = str(row, "kind"), str(row, "publicKey")
	m.DashboardURL = dashboardURL(m.DashboardURL, row)
	m.Paused, m.TestMode = types.BoolValue(row["paused"] == true), types.BoolValue(row["testMode"] == true)
	m.SkewCorrection = types.BoolValue(row["skewCorrection"] != false)
	m.SchemaMode = str(row, "schemaMode")
	m.RatePerSecond, m.DailyBudget = intVal(row, "ratePerSecond"), intVal(row, "dailyBudget")
	for k, set := range map[string]*types.Set{"tags": &m.Tags, "allowedOrigins": &m.Origins, "appIds": &m.AppIDs,
		"allowedEvents": &m.AllowedEvents, "allowedIps": &m.AllowedIPs} {
		if t := stringList(row, k); len(t) > 0 || !set.IsNull() {
			*set, _ = types.SetValueFrom(ctx, types.StringType, t)
		}
	}
	if m.WriteKey.IsUnknown() {
		m.WriteKey = types.StringNull()
	}
	if s := str(row, "secret"); !s.IsNull() {
		m.WriteKey = s
	}
}

func (m *sourceModel) body(ctx context.Context) map[string]any {
	tags := []string{}
	m.Tags.ElementsAs(ctx, &tags, false)
	b := map[string]any{"name": m.Name.ValueString(), "tags": tags, "propertyId": nil}
	if v := optStr(m.PropertyID); v != nil {
		b["propertyId"] = *v
	}
	if v := optStr(m.Kind); v != nil {
		b["kind"] = *v
	}
	// only when set: the API takes these two for public sources alone
	for k, set := range map[string]types.Set{"allowedOrigins": m.Origins, "appIds": m.AppIDs} {
		if !set.IsNull() && !set.IsUnknown() {
			xs := []string{}
			set.ElementsAs(ctx, &xs, false)
			b[k] = xs
		}
	}
	// the controls; an unset list is sent empty and an unset limit as null, so removing one from the
	// configuration clears it
	b["paused"], b["testMode"], b["skewCorrection"] = m.Paused.ValueBool(), m.TestMode.ValueBool(), m.SkewCorrection.ValueBool()
	b["schemaMode"] = nil
	if v := optStr(m.SchemaMode); v != nil {
		b["schemaMode"] = *v
	}
	for k, n := range map[string]types.Int64{"ratePerSecond": m.RatePerSecond, "dailyBudget": m.DailyBudget} {
		b[k] = nil
		if !n.IsNull() && !n.IsUnknown() {
			b[k] = n.ValueInt64()
		}
	}
	for k, set := range map[string]types.Set{"allowedEvents": m.AllowedEvents, "allowedIps": m.AllowedIPs} {
		xs := []string{}
		if !set.IsNull() && !set.IsUnknown() {
			set.ElementsAs(ctx, &xs, false)
		}
		b[k] = xs
	}
	return b
}

// intVal is a JSON number of a row as an Int64, null when absent.
func intVal(row map[string]any, k string) types.Int64 {
	if f, ok := row[k].(float64); ok {
		return types.Int64Value(int64(f))
	}
	return types.Int64Null()
}

func (r *sourceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m sourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	b := m.body(ctx)
	if b["propertyId"] == nil {
		delete(b, "propertyId") // create rejects null
	}
	// POST takes the identity, not the controls: send those with the PUT that follows
	create := map[string]any{"name": b["name"]}
	for _, k := range []string{"propertyId", "kind", "tags", "allowedOrigins", "appIds"} {
		if v, ok := b[k]; ok {
			create[k] = v
		}
	}
	var row map[string]any
	if err := r.c.Do(ctx, http.MethodPost, "sources", nil, create, &row); err != nil {
		resp.Diagnostics.AddError("Create source failed", err.Error())
		return
	}
	secret := str(row, "secret")
	id := str(row, "id").ValueString()
	if err := r.c.Do(ctx, http.MethodPut, "sources/"+id, nil, b, &row); err != nil {
		_ = r.c.Do(ctx, http.MethodDelete, "sources/"+id, nil, nil, nil) // no half-made source: the next apply starts clean
		resp.Diagnostics.AddError("Set the controls of the new source failed", err.Error())
		return
	}
	if !secret.IsNull() {
		row["secret"] = secret.ValueString() // only the create answer holds the write key
	}
	m.fill(ctx, row)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	if !resp.Diagnostics.HasError() {
		r.markOne(ctx, &resp.Diagnostics, "sources", m.Name.ValueString(), m.ID.ValueString())
	}
}

func (r *sourceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m sourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	row, err := r.c.find(ctx, "sources", "id", m.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read source failed", err.Error())
		return
	}
	if row == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	m.fill(ctx, row)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *sourceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m, st sourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var row map[string]any
	if err := r.c.Do(ctx, http.MethodPut, "sources/"+st.ID.ValueString(), nil, m.body(ctx), &row); err != nil {
		resp.Diagnostics.AddError("Update source failed", err.Error())
		return
	}
	m.WriteKey = st.WriteKey
	m.fill(ctx, row)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	if !resp.Diagnostics.HasError() {
		// a rename moves the row: release the old name first, or it stays locked for good
		if st.Name.ValueString() != m.Name.ValueString() {
			r.releaseOne(ctx, &resp.Diagnostics, "sources", st.Name.ValueString())
		}
		r.markOne(ctx, &resp.Diagnostics, "sources", m.Name.ValueString(), m.ID.ValueString())
	}
}

func (r *sourceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m sourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if err := r.c.Do(ctx, http.MethodDelete, "sources/"+m.ID.ValueString(), nil, nil, nil); err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Delete source failed", err.Error())
	}
	if !resp.Diagnostics.HasError() {
		r.releaseOne(ctx, &resp.Diagnostics, "sources", m.Name.ValueString())
	}
}

func (r *sourceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
