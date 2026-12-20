package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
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
	// PropertyIDs (AJ-12): count the events of these properties only; empty = every property.
	PropertyIDs types.List `tfsdk:"property_ids"`
	// Parameter (MK-9): `group` evaluates the definition once per group.
	Parameter types.String `tfsdk:"parameter"`
	// Kind (AJ-26): dynamic (a rule) or static (a list of members added by hand or by file).
	Kind types.String `tfsdk:"kind"`
	// Webhook (AJ-30) chooses what the audience_entered / audience_exited webhooks carry.
	Webhook types.Object `tfsdk:"webhook"`
}

// audienceWebhookModel is the `webhook` block: features, traits and event.
type audienceWebhookModel struct {
	Features types.String `tfsdk:"features"`
	Traits   types.List   `tfsdk:"traits"`
	Event    types.Bool   `tfsdk:"event"`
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
			"unit":            schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("person"), Description: "What is evaluated: person (default) or group (the groups of group_kind, from their own profile)."},
			"group_kind":      schema.StringAttribute{Optional: true, Description: "Kind of group; required when unit is group."},
			"property_ids":    schema.ListAttribute{Optional: true, ElementType: types.StringType, Description: "Count the events of these properties only (at most 20 property ids); omit for every property of the organization. Traits, preferences and scores stay organization-wide."},
			"activation_role": schema.StringAttribute{Optional: true, Description: "Group audiences only: the member role the audience is activated to (default owner); each member is sent it on their own consent."},
			"id":              computedStr("Audience id."),
			"dashboard_url":   dashboardURLAttr(),
			"name":            schema.StringAttribute{Required: true, Description: "Unique name."},
			"definition":      schema.StringAttribute{Optional: true, Description: "Audience definition v2 as JSON (use jsonencode); JSON Schema at GET /api/v1/audiences/schema. Required unless kind is static, which has none."},
			"kind":            schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("dynamic"), PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}, Description: "dynamic (default: members come from definition) or static (a list: members are added by hand or by file and never evaluated). Fixed at creation; changing it replaces the audience."},
			"webhook": schema.SingleNestedAttribute{
				Optional:    true,
				Description: "AJ-30: what the audience_entered / audience_exited webhooks of this audience carry. Left out: every feature, no traits, the event.",
				Attributes: map[string]schema.Attribute{
					"features": schema.StringAttribute{Optional: true, Description: "What `profile.features` carries: `all` (default), `none`, or a JSON array of feature keys (use `jsonencode`)."},
					"traits":   schema.ListAttribute{Optional: true, ElementType: types.StringType, Description: "Trait paths (a key, or key.path into its value) put in `profile.traits`, at most 50. Only values the audience's purpose may read are sent."},
					"event":    schema.BoolAttribute{Optional: true, Description: "Whether the webhooks carry the event that caused the change. Defaults to true."},
				},
			},
			"purpose": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("analytics"), Description: "Processing purpose."},
			"usage":   schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("export"), Description: "first_party, export, advertising or network; only first_party allows k_min below 50."},
			"k_min":   schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(50), Description: "Minimum audience size (k-anonymity)."},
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
	if live != nil {
		m.Definition = audienceDefinition(m.Definition, live)
	}
	if k, ok := row["kind"].(string); ok {
		m.Kind = types.StringValue(k)
	}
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
	if ids, ok := row["propertyIds"].([]any); ok && len(ids) > 0 {
		vals := make([]attr.Value, 0, len(ids))
		for _, id := range ids {
			if s, ok := id.(string); ok {
				vals = append(vals, types.StringValue(s))
			}
		}
		m.PropertyIDs = types.ListValueMust(types.StringType, vals)
	} else if !m.PropertyIDs.IsNull() && !m.PropertyIDs.IsUnknown() && len(m.PropertyIDs.Elements()) > 0 {
		// the server holds none: a null list is an unset scope, and an empty list in the config
		// stays empty (it means the same), so only a scope removed behind our back is cleared
		m.PropertyIDs = types.ListNull(types.StringType)
	}
	if v, ok := row["enterAfterSecs"].(float64); ok {
		m.EnterAfterSecs = types.Int64Value(int64(v))
	}
	if v, ok := row["exitGraceSecs"].(float64); ok {
		m.ExitGraceSecs = types.Int64Value(int64(v))
	}
}

func (r *audienceResource) write(ctx context.Context, method, p string, m *audienceModel, diags *diag.Diagnostics) error {
	var row map[string]any
	body := map[string]any{"name": m.Name.ValueString(), "purpose": m.Purpose.ValueString(), "kMin": m.KMin.ValueInt64()}
	if m.Kind.ValueString() == "static" {
		body["kind"] = "static"
	} else {
		def, err := parseJSONObject(m.Definition)
		if err != nil {
			return err
		}
		body["definition"] = def
	}
	if hook, err := m.webhook(ctx); err != nil {
		return err
	} else if hook != nil {
		body["webhook"] = hook
	}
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
	if !m.PropertyIDs.IsNull() && !m.PropertyIDs.IsUnknown() {
		var ids []string
		diags.Append(m.PropertyIDs.ElementsAs(ctx, &ids, false)...)
		if len(ids) > 0 {
			body["propertyIds"] = ids
		}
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

// webhook is the `webhook` object of the request (AJ-30), nil when none of its settings is given.
func (m *audienceModel) webhook(ctx context.Context) (map[string]any, error) {
	if m.Webhook.IsNull() || m.Webhook.IsUnknown() {
		return nil, nil
	}
	var w audienceWebhookModel
	if d := m.Webhook.As(ctx, &w, basetypes.ObjectAsOptions{}); d.HasError() {
		return nil, fmt.Errorf("webhook: %s", d.Errors()[0].Detail())
	}
	hook := map[string]any{}
	if f := w.Features.ValueString(); f == "all" || f == "none" {
		hook["features"] = f
	} else if f != "" {
		var keys []any
		if err := json.Unmarshal([]byte(f), &keys); err != nil {
			return nil, fmt.Errorf("webhook.features must be all, none or a JSON array of feature keys: %w", err)
		}
		hook["features"] = keys
	}
	if !w.Traits.IsNull() && !w.Traits.IsUnknown() {
		var traits []string
		if d := w.Traits.ElementsAs(ctx, &traits, false); d.HasError() {
			return nil, fmt.Errorf("webhook.traits must be a list of trait paths")
		}
		hook["traits"] = traits
	}
	if !w.Event.IsNull() && !w.Event.IsUnknown() {
		hook["event"] = w.Event.ValueBool()
	}
	if len(hook) == 0 {
		return nil, nil
	}
	return hook, nil
}

// ModifyPlan shows at plan time the same warnings apply would (AJ-14), from POST /audiences/preview.
// Advisory only: a preview that cannot be had (no token yet, engine down, a value still unknown)
// leaves the plan as it is.
func (r *audienceResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || r.c == nil {
		return
	}
	var m audienceModel
	if resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...); resp.Diagnostics.HasError() || m.Definition.IsUnknown() || m.Definition.IsNull() || m.Kind.ValueString() == "static" {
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
	if !resp.Diagnostics.HasError() {
		r.markOne(ctx, &resp.Diagnostics, "audiences", m.Name.ValueString(), m.ID.ValueString())
	}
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
	if !resp.Diagnostics.HasError() {
		// a rename moves the row: release the old name first, or it stays locked for good
		if st.Name.ValueString() != m.Name.ValueString() {
			r.releaseOne(ctx, &resp.Diagnostics, "audiences", st.Name.ValueString())
		}
		r.markOne(ctx, &resp.Diagnostics, "audiences", m.Name.ValueString(), m.ID.ValueString())
	}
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
	if !resp.Diagnostics.HasError() {
		r.releaseOne(ctx, &resp.Diagnostics, "audiences", m.Name.ValueString())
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
