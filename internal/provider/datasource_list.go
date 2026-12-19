package provider

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// List data sources over the management API (CFG-6). Each one is a file datasource_list_<name>.go.

// listDataSource reads one management collection as a JSON list: bivrotha_<typ>.items.
type listDataSource struct {
	dsBase
	typ, path, desc string
	field           string // wrapper key holding the rows when not a bare array or {items}
}

type listModel struct {
	Items types.String `tfsdk:"items"`
	Count types.Int64  `tfsdk:"total"`
}

func listDS(typ, path, desc string, field ...string) func() datasource.DataSource {
	f := "items"
	if len(field) > 0 {
		f = field[0]
	}
	return func() datasource.DataSource { return &listDataSource{typ: typ, path: path, desc: desc, field: f} }
}

// rowsIn takes a bare array, or the list under field of a wrapper object.
func rowsIn(raw any, field string) []any {
	if a, ok := raw.([]any); ok {
		return a
	}
	if m, ok := raw.(map[string]any); ok {
		if a, ok := m[field].([]any); ok {
			return a
		}
	}
	return []any{}
}

func (d *listDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + d.typ
}

func (d *listDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: d.desc + " `items` is a JSON list (use jsondecode).",
		Attributes: map[string]schema.Attribute{
			"items": schema.StringAttribute{Computed: true, Description: "The rows as JSON."},
			"total": schema.Int64Attribute{Computed: true, Description: "Number of rows (`count` is reserved by Terraform)."},
		},
	}
}

func (d *listDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	var raw any
	if err := d.c.Do(ctx, http.MethodGet, d.path, nil, nil, &raw); err != nil {
		resp.Diagnostics.AddError(fmt.Sprintf("Read %s failed", d.typ), err.Error())
		return
	}
	rows := rowsIn(raw, d.field)
	m := listModel{Items: jsonValue(types.StringNull(), rows), Count: types.Int64Value(int64(len(rows)))}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
