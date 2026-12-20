package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// POST/GET /audiences, PUT/DELETE /audiences/{id}. Destroy sends force=1 only with force_destroy (AJ-21).
type audienceResource struct{ base }

type audienceModel struct {
	ID         types.String `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	Definition types.String `tfsdk:"definition"`
	Purpose    types.String `tfsdk:"purpose"`
	Usage      types.String `tfsdk:"usage"`
	KMin       types.Int64  `tfsdk:"k_min"`
	// EnterAfterSecs and ExitGraceSecs (AJ-16): the dwell time and the exit grace.
	EnterAfterSecs types.Int64 `tfsdk:"enter_after_secs"`
	ExitGraceSecs  types.Int64 `tfsdk:"exit_grace_secs"`
	// Description (AJ-21): up to 500 characters of text saved with the audience.
	Description types.String `tfsdk:"description"`
	// ForceDestroy (AJ-21): delete although a live journey, flag, export or audience still uses it.
	ForceDestroy types.Bool `tfsdk:"force_destroy"`
	// Emit (AJ-17) says how a change is applied; the API does not store it, so state keeps what was configured.
	Emit types.String `tfsdk:"emit"`
	// DashboardURL (OP-33): where the audience is in the dashboard.
	DashboardURL   types.String `tfsdk:"dashboard_url"`
	Unit           types.String `tfsdk:"unit"`
	GroupKind      types.String `tfsdk:"group_kind"`
	ActivationRole types.String `tfsdk:"activation_role"`
	// Parameter (MK-9): `group` evaluates the definition once per group.
	Parameter types.String `tfsdk:"parameter"`
}

func newAudienceResource() resource.Resource { return &audienceResource{} }

var _ resource.ResourceWithModifyPlan = (*audienceResource)(nil)

func (r *audienceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_audience"
}

func (r *audienceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "An audience (segment) definition.",
		Attributes: map[string]schema.Attribute{
			"id":              computedStr("Audience id."),
			"dashboard_url":   dashboardURLAttr(),
			"name":            schema.StringAttribute{Required: true, Description: "Unique name."},
			"definition":      schema.StringAttribute{Required: true, Description: "Audience definition v2 as JSON (use jsonencode); JSON Schema at GET /api/v1/audiences/schema."},
			"purpose":         schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("analytics"), Description: "Processing purpose."},
			"usage":           schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("export"), Description: "first_party, export, advertising or network; only first_party allows k_min below 50."},
			"k_min":           schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(50), Description: "Minimum audience size (k-anonymity)."},
			"unit":            schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("person"), Description: "What is evaluated: person (default) or group (the groups of group_kind, from their own profile)."},
			"group_kind":      schema.StringAttribute{Optional: true, Description: "Kind of group; required when unit is group."},
			"activation_role": schema.StringAttribute{Optional: true, Description: "Group audiences only: the member role the audience is activated to (default owner); each member is sent it on their own consent."},
			"parameter": schema.StringAttribute{Optional: true, Description: "group: evaluate the one definition once per group (a store, a team), so each person is a member per group; the definition marks the event and sequence rules that read the group with \"group\": \"$group\". Fixed when the audience is created: changing it replaces the audience. Same as \"parameter\" inside the definition JSON; set one of the two.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"enter_after_secs": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0), Description: "Seconds a person must match before entering (0 = at once, at most 604800). A person who stops matching sooner never enters and no audience_entered is sent."},
			"exit_grace_secs":  schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0), Description: "Seconds a person must stop matching before leaving (0 = at once, at most 604800). A person who matches again sooner never leaves and no audience_exited is sent."},
			"description":      schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString(""), Description: "What the audience is for, up to 500 characters."},
			"force_destroy":    schema.BoolAttribute{Optional: true, Description: "Delete the audience on destroy although a live journey, an enabled flag, an export or another audience still uses it (the API answers 409 audience_in_use otherwise). Only the destroy reads it."},
			"emit":             schema.StringAttribute{Optional: true, Description: "all (default) or none. With none, a change to the definition is applied to everyone already in or out of the audience without audience_entered / audience_exited, destination messages or journeys. Not stored by the API."},
		},
	}
}

func (m *audienceModel) fill(row map[string]any) {
	m.ID, m.Name, m.Purpose = str(row, "id"), str(row, "name"), str(row, "purpose")
	m.DashboardURL = dashboardURL(m.DashboardURL, row)
	if d, ok := row["description"].(string); ok {
		m.Description = types.StringValue(d)
	}
	if _, ok := row["usage"].(string); ok {
		m.Usage = str(row, "usage")
	}
	live := row["definition"]
	// MK-9: the API always returns the parameter inside the definition; when it was configured as the
	// attribute (the definition JSON does not hold it) it is read back into the attribute.
	if d, ok := live.(map[string]any); ok {
		p, has := d["parameter"].(string)
		if _, inDef := configuredDefinition(m.Definition)["parameter"]; has && !inDef {
			rest := make(map[string]any, len(d))
			for k, v := range d {
				if k != "parameter" {
					rest[k] = v
				}
			}
			live, m.Parameter = rest, types.StringValue(p)
		} else if !has {
			m.Parameter = types.StringNull()
		}
	}
	m.Definition = audienceDefinition(m.Definition, live)
	if k, ok := row["kMin"].(float64); ok {
		m.KMin = types.Int64Value(int64(k))
	}
	if u, ok := row["unit"].(string); ok {
		m.Unit = types.StringValue(u)
	}
	if k, ok := row["groupKind"].(string); ok {
		m.GroupKind = types.StringValue(k)
	}
	if k, ok := row["activationRole"].(string); ok {
		m.ActivationRole = types.StringValue(k)
	}
	if v, ok := row["enterAfterSecs"].(float64); ok {
		m.EnterAfterSecs = types.Int64Value(int64(v))
	}
	if v, ok := row["exitGraceSecs"].(float64); ok {
		m.ExitGraceSecs = types.Int64Value(int64(v))
	}
}

func (r *audienceResource) write(ctx context.Context, method, p string, m *audienceModel, diags *diag.Diagnostics) error {
	def, err := parseJSONObject(m.Definition)
	if err != nil {
		return err
	}
	var row map[string]any
	body := map[string]any{"name": m.Name.ValueString(), "definition": def, "purpose": m.Purpose.ValueString(), "kMin": m.KMin.ValueInt64()}
	if u := m.Usage.ValueString(); u != "" {
		body["usage"] = u
	}
	if u := m.Unit.ValueString(); u != "" {
		body["unit"] = u
	}
	if p := m.Parameter.ValueString(); p != "" {
		body["parameter"] = p
	}
	if k := m.GroupKind.ValueString(); k != "" {
		body["groupKind"] = k
	}
	if k := m.ActivationRole.ValueString(); k != "" {
		body["activationRole"] = k
	}
	if !m.EnterAfterSecs.IsNull() && !m.EnterAfterSecs.IsUnknown() {
		body["enterAfterSecs"] = m.EnterAfterSecs.ValueInt64()
	}
	if !m.ExitGraceSecs.IsNull() && !m.ExitGraceSecs.IsUnknown() {
		body["exitGraceSecs"] = m.ExitGraceSecs.ValueInt64()
	}
	if e := m.Emit.ValueString(); e != "" {
		body["emit"] = e
	}
	if !m.Description.IsNull() && !m.Description.IsUnknown() {
		body["description"] = m.Description.ValueString()
	}
	if err := r.c.Do(ctx, method, p, nil, body, &row); err != nil {
		return err
	}
	m.fill(row)
	diags.Append(audienceWarnings(row)...)
	return nil
}

// ModifyPlan shows at plan time the same warnings apply would (AJ-14), from POST /audiences/preview.
// Advisory only: a preview that cannot be had (no token yet, engine down, a value still unknown)
// leaves the plan as it is.
func (r *audienceResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || r.c == nil {
		return
	}
	var m audienceModel
	if resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...); resp.Diagnostics.HasError() || m.Definition.IsUnknown() || m.Definition.IsNull() {
		return
	}
	def, err := parseJSONObject(m.Definition)
	if err != nil {
		return
	}
	body := map[string]any{"definition": def, "leaves": false}
	if !m.Purpose.IsUnknown() && m.Purpose.ValueString() != "" {
		body["purpose"] = m.Purpose.ValueString()
	}
	if !m.Usage.IsUnknown() && m.Usage.ValueString() != "" {
		body["usage"] = m.Usage.ValueString()
	}
	if !m.KMin.IsUnknown() && !m.KMin.IsNull() {
		body["kMin"] = m.KMin.ValueInt64()
	}
	var row map[string]any
	if err := r.c.Do(ctx, http.MethodPost, "audiences/preview", nil, body, &row); err != nil {
		return
	}
	resp.Diagnostics.Append(audienceWarnings(row)...)
}

func (r *audienceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m audienceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.write(ctx, http.MethodPost, "audiences", &m, &resp.Diagnostics); err != nil {
		resp.Diagnostics.AddError("Create audience failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *audienceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m audienceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	row, err := r.c.find(ctx, "audiences", "id", m.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read audience failed", err.Error())
		return
	}
	if row == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	m.fill(row)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *audienceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m, st audienceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	m.ID = st.ID
	if err := r.write(ctx, http.MethodPut, "audiences/"+st.ID.ValueString(), &m, &resp.Diagnostics); err != nil {
		resp.Diagnostics.AddError("Update audience failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *audienceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m audienceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	q := url.Values{}
	if m.ForceDestroy.ValueBool() {
		q.Set("force", "1")
	}
	if err := r.c.Do(ctx, http.MethodDelete, "audiences/"+m.ID.ValueString(), q, nil, nil); err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Delete audience failed", err.Error())
	}
}

func (r *audienceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// configuredDefinition is the configured definition JSON as an object (empty when unset or invalid).
func configuredDefinition(s types.String) map[string]any {
	m, err := parseJSONObject(s)
	if err != nil {
		return map[string]any{}
	}
	return m
}

// audienceDefinition keeps the configured string when it means what the API stored: the API fills
// the defaults of the short form (event where [] and op gte, sequence then_absent false) and
// stores neq as ne, so the plan side gets the same treatment before the comparison.
func audienceDefinition(prior types.String, live any) types.String {
	if !prior.IsNull() && !prior.IsUnknown() {
		var p any
		if json.Unmarshal([]byte(prior.ValueString()), &p) == nil && reflect.DeepEqual(audienceDefaults(p), normalize(live)) {
			return prior
		}
	}
	return jsonValue(types.StringNull(), live)
}

func audienceDefaults(v any) any {
	switch x := v.(type) {
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = audienceDefaults(e)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(x)+2)
		for k, e := range x {
			out[k] = audienceDefaults(e)
		}
		if out["op"] == "neq" {
			out["op"] = "ne"
		}
		switch out["type"] {
		case "event":
			if _, ok := out["where"]; !ok {
				out["where"] = []any{}
			}
			if _, ok := out["op"]; !ok {
				out["op"] = "gte"
			}
		case "sequence":
			if _, ok := out["then_absent"]; !ok {
				out["then_absent"] = false
			}
		}
		return out
	}
	return v
}
