package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// bivrotha_catalog_owners: the owner (seller) records of one catalog (MK-106). Owners are data the
// platform's callers write (PUT /v1/catalog/owners), not config, so there is a data source and no resource.
type catalogOwnersDataSource struct{ dsBase }

func newCatalogOwnersDataSource() datasource.DataSource { return &catalogOwnersDataSource{} }

type catalogOwnersModel struct {
	Catalog types.String `tfsdk:"catalog"`
	Status  types.String `tfsdk:"status"`
	Items   types.String `tfsdk:"items"`
	Count   types.Int64  `tfsdk:"total"`
}

func (d *catalogOwnersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_catalog_owners"
}

func (d *catalogOwnersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "The owner (seller) records of a catalog: id, status (active, paused, suspended), rating and attributes. `items` is a JSON list (use jsondecode).",
		Attributes: map[string]schema.Attribute{
			"catalog": schema.StringAttribute{Optional: true, Description: "The catalog name. Default `default`."},
			"status":  schema.StringAttribute{Optional: true, Description: "Only owners in this status: `active`, `paused` or `suspended`."},
			"items":   schema.StringAttribute{Computed: true, Description: "The rows as JSON."},
			"total":   schema.Int64Attribute{Computed: true, Description: "Number of rows."},
		},
	}
}

func (d *catalogOwnersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var m catalogOwnersModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	q := url.Values{"limit": {"1000"}}
	if m.Catalog.ValueString() != "" {
		q.Set("catalog", m.Catalog.ValueString())
	}
	if m.Status.ValueString() != "" {
		q.Set("status", m.Status.ValueString())
	}
	rows := []any{}
	for {
		var page struct {
			Owners     []any   `json:"owners"`
			NextCursor *string `json:"nextCursor"`
		}
		if err := d.c.Do(ctx, http.MethodGet, "catalogs/owners", q, nil, &page); err != nil {
			resp.Diagnostics.AddError("Read catalog owners failed", err.Error())
			return
		}
		rows = append(rows, page.Owners...)
		if page.NextCursor == nil || *page.NextCursor == "" {
			break
		}
		q.Set("cursor", *page.NextCursor)
	}
	m.Items = jsonValue(types.StringNull(), rows)
	m.Count = types.Int64Value(int64(len(rows)))
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
