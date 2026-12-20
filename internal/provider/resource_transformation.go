package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/defaults"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setdefault"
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
	// Where it runs (empty = any) and its place in the chain (ascending, ties by name).
	PropertyIDs types.Set    `tfsdk:"property_ids"`
	Sources     types.Set    `tfsdk:"sources"`
	Connectors  types.Set    `tfsdk:"connectors"`
	Order       types.Int64  `tfsdk:"order"`
	Scope       types.String `tfsdk:"scope"`
	Version     types.Int64  `tfsdk:"version"`
}

// emptySet is the default of a scope: the transformation applies to every value.
func emptySet() defaults.Set {
	return setdefault.StaticValue(types.SetValueMust(types.StringType, []attr.Value{}))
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
			"property_ids": schema.SetAttribute{Optional: true, Computed: true, ElementType: types.StringType, Default: emptySet(),
				Description: "Property ids it applies to; empty = every property."},
			"sources": schema.SetAttribute{Optional: true, Computed: true, ElementType: types.StringType, Default: emptySet(),
				Description: "Source keys it applies to; empty = every source."},
			"connectors": schema.SetAttribute{Optional: true, Computed: true, ElementType: types.StringType, Default: emptySet(),
				Description: "Connector catalog ids it applies to; empty = every connector."},
			"order": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(100),
				Description: "Place in the chain: ascending, ties by name (0 to 10000)."},
			"scope": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("ingest"),
				Description: "`ingest` (default) rewrites the event before it is stored; `destination` runs for one destination only, at delivery, named by that destination's `transformation`. A destination-scoped transformation cannot set property_ids, sources or connectors."},
			"version": schema.Int64Attribute{Computed: true, Description: "Active version."},
		},
	}
}

func (m *transformationModel) fill(ctx context.Context, row map[string]any) {
	m.Name, m.EventName, m.Kind, m.Source = str(row, "name"), str(row, "eventName"), str(row, "kind"), str(row, "source")
	m.ID = m.Name
	m.Spec = jsonValue(m.Spec, row["spec"])
	for k, set := range map[string]*types.Set{"propertyIds": &m.PropertyIDs, "sources": &m.Sources, "connectors": &m.Connectors} {
		*set, _ = types.SetValueFrom(ctx, types.StringType, stringList(row, k))
	}
	if v, ok := row["scope"].(string); ok && v != "" {
		m.Scope = types.StringValue(v)
	}
	if v, ok := row["order"].(float64); ok {
		m.Order = types.Int64Value(int64(v))
	}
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
		"spec": spec, "source": m.Source.ValueString(), "active": true, "order": m.Order.ValueInt64(), "scope": m.Scope.ValueString()}
	// always sent, empty included: an empty scope means "any" and must clear a scope removed from the config
	for k, set := range map[string]types.Set{"propertyIds": m.PropertyIDs, "sources": m.Sources, "connectors": m.Connectors} {
		xs := []string{}
		set.ElementsAs(ctx, &xs, false)
		body[k] = xs
	}
	if err := r.c.Do(ctx, method, p, nil, body, &row); err != nil {
		return err
	}
	m.fill(ctx, row)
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
	if !resp.Diagnostics.HasError() {
		r.markOne(ctx, &resp.Diagnostics, "transformations", m.Name.ValueString(), m.ID.ValueString())
	}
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
	m.fill(ctx, row)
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
	if !resp.Diagnostics.HasError() {
		r.markOne(ctx, &resp.Diagnostics, "transformations", m.Name.ValueString(), m.ID.ValueString())
	}
}

func (r *transformationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m transformationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if err := r.c.Do(ctx, http.MethodDelete, "transformations/"+m.ID.ValueString(), nil, nil, nil); err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Delete transformation failed", err.Error())
	}
	if !resp.Diagnostics.HasError() {
		r.releaseOne(ctx, &resp.Diagnostics, "transformations", m.Name.ValueString())
	}
}

func (r *transformationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
