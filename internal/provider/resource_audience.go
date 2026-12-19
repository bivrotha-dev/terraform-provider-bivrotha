package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// POST/GET /audiences, PUT/DELETE /audiences/{id}.
type audienceResource struct{ base }

type audienceModel struct {
	ID             types.String `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	Definition     types.String `tfsdk:"definition"`
	Purpose        types.String `tfsdk:"purpose"`
	Usage          types.String `tfsdk:"usage"`
	KMin           types.Int64  `tfsdk:"k_min"`
	Unit           types.String `tfsdk:"unit"`
	GroupKind      types.String `tfsdk:"group_kind"`
	ActivationRole types.String `tfsdk:"activation_role"`
}

func newAudienceResource() resource.Resource { return &audienceResource{} }

func (r *audienceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_audience"
}

func (r *audienceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "An audience (segment) definition.",
		Attributes: map[string]schema.Attribute{
			"id":              computedStr("Audience id."),
			"name":            schema.StringAttribute{Required: true, Description: "Unique name."},
			"definition":      schema.StringAttribute{Required: true, Description: "Audience definition v2 as JSON (use jsonencode); JSON Schema at GET /api/v1/audiences/schema."},
			"purpose":         schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("analytics"), Description: "Processing purpose."},
			"usage":           schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("export"), Description: "first_party, export, advertising or network; only first_party allows k_min below 50."},
			"k_min":           schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(50), Description: "Minimum audience size (k-anonymity)."},
			"unit":            schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("person"), Description: "What is evaluated: person (default) or group (the groups of group_kind, from their own profile)."},
			"group_kind":      schema.StringAttribute{Optional: true, Description: "Kind of group; required when unit is group."},
			"activation_role": schema.StringAttribute{Optional: true, Description: "Group audiences only: the member role the audience is activated to (default owner); each member is sent it on their own consent."},
		},
	}
}

func (m *audienceModel) fill(row map[string]any) {
	m.ID, m.Name, m.Purpose = str(row, "id"), str(row, "name"), str(row, "purpose")
	if _, ok := row["usage"].(string); ok {
		m.Usage = str(row, "usage")
	}
	m.Definition = audienceDefinition(m.Definition, row["definition"])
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
}

func (r *audienceResource) write(ctx context.Context, method, p string, m *audienceModel) error {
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
	if k := m.GroupKind.ValueString(); k != "" {
		body["groupKind"] = k
	}
	if k := m.ActivationRole.ValueString(); k != "" {
		body["activationRole"] = k
	}
	if err := r.c.Do(ctx, method, p, nil, body, &row); err != nil {
		return err
	}
	m.fill(row)
	return nil
}

func (r *audienceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m audienceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.write(ctx, http.MethodPost, "audiences", &m); err != nil {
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
	if err := r.write(ctx, http.MethodPut, "audiences/"+st.ID.ValueString(), &m); err != nil {
		resp.Diagnostics.AddError("Update audience failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *audienceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m audienceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if err := r.c.Do(ctx, http.MethodDelete, "audiences/"+m.ID.ValueString(), nil, nil, nil); err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Delete audience failed", err.Error())
	}
}

func (r *audienceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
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
