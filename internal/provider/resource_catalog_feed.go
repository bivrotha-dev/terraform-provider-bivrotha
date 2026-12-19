package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newCatalogFeedResource() resource.Resource {
	return &docResource{
		typ:  "catalog_feed",
		desc: "A pull feed that fills a recommendation catalog (REC-3). Changing the url, format, mode, interval or column mapping updates the feed in place and keeps its hook token; changing the catalog replaces the feed.",
		fields: []field{
			{tf: "catalog", api: "catalog", required: true, replace: true, desc: "Catalog name."},
			{tf: "url", api: "url", required: true, desc: "https URL of the feed. A delta feed (mode upsert) may carry {lastRunAt} or {lastRunAtUnix} in the path or query."},
			{tf: "format", api: "format", required: true, desc: "json, csv or product_xml."},
			{tf: "mode", api: "mode", def: "replace", desc: "replace or upsert."},
			{tf: "every_minutes", api: "everyMinutes", kind: kNumber, def: float64(60), desc: "Pull interval, 5-10080."},
			{tf: "field_map", api: "fieldMap", kind: kJSON, desc: "Column mapping as JSON (use jsonencode): item field or attributes.<name> to the feed's source column, e.g. {\"owner\" = \"custom_label_0\"}."},
			{tf: "hook_token", api: "hookToken", computed: true, sensitive: true, desc: "Change-hook token (X-Bivrotha-Feed-Token), set when the feed is created and kept on updates. It is not returned for an imported feed; rotate it with POST /catalogs/feeds/rotate-token."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "catalogs/feeds", nil, "id", sv(v, "$id"))
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			var out vals
			if prior == nil {
				err := c.Do(ctx, http.MethodPost, "catalogs/feeds", nil, without(v, "hookToken"), &out)
				return out, err
			}
			// In place: id and hook token stay, so the token is carried over from the state.
			body := vals{}
			for _, k := range []string{"url", "format", "mode", "everyMinutes", "fieldMap"} {
				if x, ok := v[k]; ok {
					body[k] = x
				}
			}
			if _, set := v["fieldMap"]; !set {
				if _, had := prior["fieldMap"]; had {
					body["fieldMap"] = map[string]any{} // removed from the config: clear it
				}
			}
			if err := c.Do(ctx, http.MethodPatch, "catalogs/feeds", q("id", sv(v, "$id")), body, &out); err != nil {
				return nil, err
			}
			if t, ok := prior["hookToken"]; ok {
				out["hookToken"] = t
			}
			return out, nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "catalogs/feeds", q("id", sv(v, "$id")), nil, nil)
		},
	}
}
