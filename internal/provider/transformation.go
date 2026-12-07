package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// POST/GET /transformations, PUT/DELETE /transformations/{name}. Each write appends an immutable version; delete deactivates.
type transformationResource struct{ base }

type transformationModel struct {
	ID        types.String `tfsdk:"id"`
	Name      types.String `tfsdk:"name"`
	EventName types.String `tfsdk:"event_name"`
	Kind      types.String `tfsdk:"kind"`
	Spec      types.String `tfsdk:"spec"`
	Source    types.String `tfsdk:"source"`
	Version   types.Int64  `tfsdk:"version"`
}

func newTransformationResource() resource.Resource { return &transformationResource{} }

func (r *transformationResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_transformation"
}

func (r *transformationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "An event transformation (DSL ops or JavaScript). Each change publishes a new version; destroy deactivates it.",
		Attributes: map[string]schema.Attribute{
			"id":         computedStr("Same as name."),
			"name":       schema.StringAttribute{Required: true, Description: "Unique name.", PlanModifiers: replaceStr()},
			"event_name": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("*"), Description: "Event it applies to, `*` for all."},
			"kind":       schema.StringAttribute{Required: true, Description: "dsl or js."},
			"spec":       schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("{}"), Description: "DSL spec as a JSON object with `ops` (kind = dsl)."},
			"source":     schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString(""), Description: "JavaScript source (kind = js)."},
			"version":    schema.Int64Attribute{Computed: true, Description: "Active version."},
		},
	}
}

func (m *transformationModel) fill(row map[string]any) {
	m.Name, m.EventName, m.Kind, m.Source = str(row, "name"), str(row, "eventName"), str(row, "kind"), str(row, "source")
	m.ID = m.Name
	m.Spec = jsonValue(m.Spec, row["spec"])
	if v, ok := row["version"].(float64); ok {
		m.Version = types.Int64Value(int64(v))
	}
}

func (r *transformationResource) write(ctx context.Context, method, p string, m *transformationModel) error {
	spec, err := parseJSONObject(m.Spec)
	if err != nil {
		return err
	}
	var row map[string]any
	body := map[string]any{"name": m.Name.ValueString(), "eventName": m.EventName.ValueString(), "kind": m.Kind.ValueString(),
		"spec": spec, "source": m.Source.ValueString(), "active": true}
	if err := r.c.Do(ctx, method, p, nil, body, &row); err != nil {
		return err
	}
	m.fill(row)
	return nil
}

func (r *transformationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m transformationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.write(ctx, http.MethodPost, "transformations", &m); err != nil {
		resp.Diagnostics.AddError("Create transformation failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *transformationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m transformationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	row, err := r.c.find(ctx, "transformations", "name", m.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read transformation failed", err.Error())
		return
	}
	if row == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	m.fill(row)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *transformationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m transformationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.write(ctx, http.MethodPut, "transformations/"+m.Name.ValueString(), &m); err != nil {
		resp.Diagnostics.AddError("Update transformation failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *transformationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m transformationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if err := r.c.Do(ctx, http.MethodDelete, "transformations/"+m.ID.ValueString(), nil, nil, nil); err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Delete transformation failed", err.Error())
	}
}

func (r *transformationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
