package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
)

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
			"default_sharing": c, "interest_context": c, "status": c, "version": schema.Int64Attribute{Computed: true},
		},
	}
}

func (d *schemaDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m schemaModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	row, err := getSchema(ctx, d.c, m.EventName.ValueString(), "")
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
