package provider

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// CFG-6: the rest of the config-as-code kinds (recommendationSlots, catalogFeeds, computedTraits,
// warehouseExports, preferenceDefinitions), matching sdk/cli/src/apply/kinds.ts, plus list data sources.

func newRecommendationSlotResource() resource.Resource {
	put := func(ctx context.Context, c *Client, v vals) (vals, error) {
		return nil, c.Do(ctx, http.MethodPut, "catalogs/slots", nil, without(v), nil)
	}
	return &docResource{
		typ:  "recommendation_slot",
		desc: "A named recommendation slot (REC-4): catalog, strategy, filters, rules and an optional experiment flag.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Slot name."},
			{tf: "catalog", api: "catalog", required: true, desc: "Catalog name."},
			{tf: "strategy", api: "strategy", def: "for_you", desc: "Default strategy."},
			{tf: "filters", api: "filters", kind: kJSON, def: "{}", desc: "Filters as JSON (use jsonencode)."},
			{tf: "rules", api: "rules", kind: kJSON, def: "{}", desc: "Merchandising rules as JSON."},
			{tf: "limit", api: "limit", kind: kNumber, def: float64(10), desc: "Items returned, 1-100."},
			{tf: "flag_key", api: "flagKey", desc: "Flag whose variants pick the strategy."},
			{tf: "variant_strategies", api: "variantStrategies", kind: kJSON, def: "{}", desc: "Variant key -> strategy, as JSON."},
		},
		id:     func(v vals) string { return sv(v, "name") },
		fromID: func(id string) vals { return vals{"name": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "catalogs/slots", nil, "name", sv(v, "name"))
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) { return put(ctx, c, v) },
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "catalogs/slots", q("name", sv(v, "name")), nil, nil)
		},
	}
}

func newCatalogFeedResource() resource.Resource {
	create := func(ctx context.Context, c *Client, v vals) (vals, error) {
		var out vals
		err := c.Do(ctx, http.MethodPost, "catalogs/feeds", nil, without(v), &out)
		return out, err
	}
	return &docResource{
		typ:  "catalog_feed",
		desc: "A pull feed that fills a recommendation catalog (REC-3). Any change replaces the feed (new hook token).",
		fields: []field{
			{tf: "catalog", api: "catalog", required: true, replace: true, desc: "Catalog name."},
			{tf: "url", api: "url", required: true, replace: true, desc: "https URL of the feed."},
			{tf: "format", api: "format", required: true, replace: true, desc: "json, csv or product_xml."},
			{tf: "mode", api: "mode", def: "replace", replace: true, desc: "replace or upsert."},
			{tf: "every_minutes", api: "everyMinutes", kind: kNumber, def: float64(60), replace: true, desc: "Pull interval, 5-10080."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "catalogs/feeds", nil, "id", sv(v, "$id"))
		},
		// Every field forces replacement, so write only ever creates.
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) { return create(ctx, c, v) },
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "catalogs/feeds", q("id", sv(v, "$id")), nil, nil)
		},
	}
}

func newComputedTraitResource() resource.Resource {
	return &docResource{
		typ:  "computed_trait",
		desc: "A computed trait (PRO-11): a counter or aggregate over events, returned on the profile.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Trait name (^[a-z][a-z0-9_]{0,63}$)."},
			{tf: "event", api: "event", required: true, desc: "Event name."},
			{tf: "where", api: "where", kind: kJSON, def: "[]", desc: "JSON list of {path, op, value}."},
			{tf: "field", api: "property", desc: "Event field aggregated (needed except for count and last_at)."},
			{tf: "agg", api: "agg", required: true, desc: "Aggregate (count, sum, avg, min, max, last, last_at, ...)."},
			{tf: "window_days", api: "windowDays", kind: kNumber, required: true, desc: "Window, 1-366 days."},
		},
		id:     func(v vals) string { return sv(v, "name") },
		fromID: func(id string) vals { return vals{"name": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "computed-traits", nil, "name", sv(v, "name"))
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			return nil, c.Do(ctx, http.MethodPut, "computed-traits", nil, without(v), nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "computed-traits", q("name", sv(v, "name")), nil, nil)
		},
	}
}

func newWarehouseExportResource() resource.Resource {
	return &docResource{
		typ:  "warehouse_export",
		desc: "A scheduled warehouse export (PRO-13, WH-2). Only `active` changes in place; any design change replaces it (the next run starts from the beginning of the dataset).",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Export name."},
			{tf: "connection_id", api: "connectionId", required: true, replace: true, desc: "Warehouse connection id."},
			{tf: "dataset", api: "dataset", required: true, replace: true, desc: "events, profiles, audience_membership or consent_receipts."},
			{tf: "format", api: "format", def: "ndjson.gz", replace: true, desc: "ndjson.gz or csv."},
			{tf: "prefix", api: "prefix", def: "", replace: true, desc: "Object key prefix."},
			{tf: "purpose", api: "purpose", replace: true, desc: "Consent purpose the export runs under."},
			{tf: "interval_seconds", api: "intervalSeconds", kind: kNumber, replace: true, desc: "Run interval in seconds."},
			{tf: "active", api: "active", kind: kBool, def: true, desc: "Whether the export runs."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "warehouse/exports", nil, "id", sv(v, "$id"))
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			if prior != nil {
				id := sv(prior, "$id")
				return vals{"id": id}, c.Do(ctx, http.MethodPatch, "warehouse/exports/"+id, nil, vals{"active": v["active"]}, nil)
			}
			var out vals
			if err := c.Do(ctx, http.MethodPost, "warehouse/exports", nil, without(v, "active"), &out); err != nil {
				return nil, err
			}
			if a, ok := v["active"].(bool); ok && !a {
				err := c.Do(ctx, http.MethodPatch, "warehouse/exports/"+sv(out, "id"), nil, vals{"active": false}, nil)
				return out, err
			}
			return out, nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "warehouse/exports/"+sv(v, "$id"), nil, nil, nil)
		},
	}
}

func newPreferenceDefinitionResource() resource.Resource {
	return &docResource{
		typ:  "preference_definition",
		desc: "A custom preference key (PREF-3). The standard keys are built in and not managed here.",
		fields: []field{
			{tf: "key", api: "key", required: true, replace: true, desc: "Preference key."},
			{tf: "type", api: "type", required: true, desc: "boolean, string, number or enum."},
			{tf: "allowed", api: "allowed", kind: kStrings, desc: "Allowed values (enum)."},
			{tf: "description", api: "description", def: "", desc: "What the preference means."},
		},
		id:     func(v vals) string { return sv(v, "key") },
		fromID: func(id string) vals { return vals{"key": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r struct {
				Custom []map[string]any `json:"custom"`
			}
			if err := c.Do(ctx, http.MethodGet, "preferences/definitions", nil, nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			for _, row := range r.Custom {
				if sv(row, "key") == sv(v, "key") {
					return row, nil
				}
			}
			return nil, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := without(v)
			if body["allowed"] == nil {
				body["allowed"] = []any{}
			}
			return nil, c.Do(ctx, http.MethodPut, "preferences/definitions", nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "preferences/definitions", q("key", sv(v, "key")), nil, nil)
		},
	}
}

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
