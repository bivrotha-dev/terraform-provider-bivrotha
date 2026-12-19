package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newCatalogResource() resource.Resource {
	put := func(ctx context.Context, c *Client, v vals) (vals, error) {
		body := vals{"name": v["name"], "description": sv(v, "description")}
		if s, ok := v["sellScore"]; ok {
			body["sellScore"] = s
		}
		return nil, c.Do(ctx, http.MethodPut, "catalogs", nil, body, nil)
	}
	return &docResource{
		typ:  "catalog",
		desc: "A named recommendation catalog (REC-4). Destroy deletes it with its items and feeds.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Catalog name (^[a-z0-9][a-z0-9_-]{0,63}$)."},
			{tf: "description", api: "description", def: "", desc: "What the catalog holds."},
			{tf: "sell_score", api: "sellScore", kind: kJSON, desc: "Sell-through score (MK-38) as JSON {enabled, horizonDays} (horizonDays 7-90, default 30; use jsonencode). Off by default; the model trains weekly once the catalog has 500 listed items with sales. Leave it out to keep the current setting."},
		},
		id:     func(v vals) string { return sv(v, "name") },
		fromID: func(id string) vals { return vals{"name": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			row, err := c.findIn(ctx, "catalogs", nil, "name", sv(v, "name"))
			// the live setting also carries status, auc and examples: they are results, not configuration
			if m, ok := row["sellScore"].(map[string]any); ok && err == nil {
				row["sellScore"] = map[string]any{"enabled": m["enabled"], "horizonDays": m["horizonDays"]}
			}
			return row, err
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) { return put(ctx, c, v) },
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "catalogs", q("name", sv(v, "name")), nil, nil)
		},
	}
}
