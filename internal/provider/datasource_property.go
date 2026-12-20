package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// bivrotha_property: look up an existing property by id.
type propertyDataSource struct{ dsBase }

func newPropertyDataSource() datasource.DataSource { return &propertyDataSource{} }

func (d *propertyDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_property"
}

func (d *propertyDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	c := schema.StringAttribute{Computed: true}
	resp.Schema = schema.Schema{
		Description: "Looks up a property by id.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Required: true}, "org_id": c, "niche_node": c, "secondary_niche_node": c, "sharing_mode": c,
			"environment": c, "public_key": c, "created_at": c, "timezone": c, "dashboard_url": c,
			"domains":         schema.ListAttribute{Computed: true, ElementType: types.StringType},
			"trusted_proxies": schema.ListAttribute{Computed: true, ElementType: types.StringType},
			"test_mode":       schema.BoolAttribute{Computed: true, Description: "Test mode: every call to the property is a test call. See /docs/guides/test-mode."},
		},
	}
}

func (d *propertyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m propertyModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	row, err := d.c.find(ctx, "properties", "id", m.ID.ValueString())
	if err == nil && row == nil {
		resp.Diagnostics.AddError("Property not found", m.ID.ValueString())
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Read property failed", err.Error())
		return
	}
	m.fill(ctx, row)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
