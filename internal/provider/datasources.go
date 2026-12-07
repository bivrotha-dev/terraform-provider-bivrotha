package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type dsBase struct{ c *Client }

func (b *dsBase) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	var x base
	x.setClient(req.ProviderData, &resp.Diagnostics)
	b.c = x.c
}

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
			"id": schema.StringAttribute{Required: true}, "org_id": c, "niche_node": c, "sharing_mode": c,
			"environment": c, "public_key": c, "created_at": c,
			"domains": schema.ListAttribute{Computed: true, ElementType: types.StringType},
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

// bivrotha_schema: the latest version of an event schema.
type schemaDataSource struct{ dsBase }

func newSchemaDataSource() datasource.DataSource { return &schemaDataSource{} }

func (d *schemaDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_schema"
}

func (d *schemaDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	c := schema.StringAttribute{Computed: true}
	resp.Schema = schema.Schema{
		Description: "Reads the latest version of an event schema.",
		Attributes: map[string]schema.Attribute{
			"event_name": schema.StringAttribute{Required: true}, "id": c, "json_schema": c,
			"default_sharing": c, "status": c, "version": schema.Int64Attribute{Computed: true},
		},
	}
}

func (d *schemaDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m schemaModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	row, err := getSchema(ctx, d.c, m.EventName.ValueString())
	if err == nil && row == nil {
		resp.Diagnostics.AddError("Schema not found", m.EventName.ValueString())
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Read schema failed", err.Error())
		return
	}
	m.fill(row)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
