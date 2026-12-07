package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// The API has POST/GET /api/v1/properties only: no update and no delete route.
type propertyResource struct{ base }

type propertyModel struct {
	ID          types.String `tfsdk:"id"`
	OrgID       types.String `tfsdk:"org_id"`
	NicheNode   types.String `tfsdk:"niche_node"`
	SharingMode types.String `tfsdk:"sharing_mode"`
	Environment types.String `tfsdk:"environment"`
	PublicKey   types.String `tfsdk:"public_key"`
	Domains     types.List   `tfsdk:"domains"`
	CreatedAt   types.String `tfsdk:"created_at"`
}

func newPropertyResource() resource.Resource { return &propertyResource{} }

func (r *propertyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_property"
}

func computedStr(desc string) schema.StringAttribute {
	return schema.StringAttribute{Computed: true, Description: desc,
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}
}

func replaceStr() []planmodifier.String {
	return []planmodifier.String{stringplanmodifier.RequiresReplace()}
}

func (r *propertyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A property (site or app). The API cannot update or delete properties: every change forces a new property, and destroy only removes it from state.",
		Attributes: map[string]schema.Attribute{
			"id":           computedStr("Property id."),
			"org_id":       computedStr("Owning organization (the provider's org)."),
			"niche_node":   schema.StringAttribute{Optional: true, Description: "Taxonomy niche node.", PlanModifiers: replaceStr()},
			"sharing_mode": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("private"), Description: "private, network or collab.", PlanModifiers: replaceStr()},
			"environment":  schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("prod"), Description: "dev, staging or prod.", PlanModifiers: replaceStr()},
			"public_key":   computedStr("Public key."),
			"domains": schema.ListAttribute{Computed: true, ElementType: types.StringType, Description: "Verified domains.",
				PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()}},
			"created_at": computedStr("Creation time."),
		},
	}
}

func (m *propertyModel) fill(ctx context.Context, row map[string]any) {
	m.ID, m.OrgID, m.PublicKey, m.CreatedAt = str(row, "id"), str(row, "orgId"), str(row, "publicKey"), str(row, "createdAt")
	m.NicheNode, m.SharingMode, m.Environment = str(row, "nicheNode"), str(row, "sharingMode"), str(row, "environment")
	m.Domains, _ = types.ListValueFrom(ctx, types.StringType, stringList(row, "domains"))
}

func (r *propertyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m propertyModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := map[string]any{"orgId": r.c.Org, "sharingMode": m.SharingMode.ValueString(), "environment": m.Environment.ValueString()}
	if v := optStr(m.NicheNode); v != nil {
		body["nicheNode"] = *v
	}
	var row map[string]any
	if err := r.c.Do(ctx, http.MethodPost, "properties", nil, body, &row); err != nil {
		resp.Diagnostics.AddError("Create property failed", err.Error())
		return
	}
	m.fill(ctx, row)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *propertyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m propertyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	row, err := r.c.find(ctx, "properties", "id", m.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read property failed", err.Error())
		return
	}
	if row == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	m.fill(ctx, row)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *propertyResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("Not supported", "Properties cannot be updated; every attribute forces replacement.")
}

func (r *propertyResource) Delete(_ context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	resp.Diagnostics.AddWarning("Property not deleted", "The Bivrotha API has no delete for properties; it was removed from Terraform state only.")
}

func (r *propertyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
