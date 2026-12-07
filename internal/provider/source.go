package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// A source is a write key: POST/GET /sources, PUT/DELETE /sources/{id} (delete revokes the key).
type sourceResource struct{ base }

type sourceModel struct {
	ID         types.String `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	PropertyID types.String `tfsdk:"property_id"`
	Tags       types.Set    `tfsdk:"tags"`
	Prefix     types.String `tfsdk:"prefix"`
	WriteKey   types.String `tfsdk:"write_key"`
}

func newSourceResource() resource.Resource { return &sourceResource{} }

func (r *sourceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_source"
}

func (r *sourceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	wk := computedStr("The write key secret. Returned only at creation, so it is empty after import.")
	wk.Sensitive = true
	resp.Schema = schema.Schema{
		Description: "An event source (a write key). Destroy revokes the key.",
		Attributes: map[string]schema.Attribute{
			"id":          computedStr("Key id."),
			"name":        schema.StringAttribute{Required: true, Description: "Source name (immutable).", PlanModifiers: replaceStr()},
			"property_id": schema.StringAttribute{Optional: true, Description: "Property the key is bound to."},
			"tags":        schema.SetAttribute{Optional: true, ElementType: types.StringType, Description: "Tags."},
			"prefix":      computedStr("Public key prefix."),
			"write_key":   wk,
		},
	}
}

func (m *sourceModel) fill(ctx context.Context, row map[string]any) {
	m.ID, m.Name, m.PropertyID, m.Prefix = str(row, "id"), str(row, "name"), str(row, "propertyId"), str(row, "prefix")
	if t := stringList(row, "tags"); len(t) > 0 || !m.Tags.IsNull() {
		m.Tags, _ = types.SetValueFrom(ctx, types.StringType, t)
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
	return b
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
	var row map[string]any
	if err := r.c.Do(ctx, http.MethodPost, "sources", nil, b, &row); err != nil {
		resp.Diagnostics.AddError("Create source failed", err.Error())
		return
	}
	m.fill(ctx, row)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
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
}

func (r *sourceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m sourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if err := r.c.Do(ctx, http.MethodDelete, "sources/"+m.ID.ValueString(), nil, nil, nil); err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Delete source failed", err.Error())
	}
}

func (r *sourceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
