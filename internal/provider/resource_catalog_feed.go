package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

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
