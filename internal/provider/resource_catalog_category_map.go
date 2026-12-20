package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// RC-41: one entry of the organisation's category map (PUT /catalogs/category-map is a batch of
// entries; this resource writes the one entry it owns and a null for it on destroy).
func newCatalogCategoryMapResource() resource.Resource {
	put := func(ctx context.Context, c *Client, category string, nodes any) error {
		return c.Do(ctx, http.MethodPut, "catalogs/category-map", nil, vals{category: nodes}, nil)
	}
	return &docResource{
		typ:  "catalog_category_map",
		desc: "One entry of the category map of the organisation's catalogs (RC-41): a category path as items spell it maps to up to 5 shared taxonomy nodes with weights. An item at or below the path takes them when it is written or re-mapped (POST /catalogs/remap). Destroy deletes the entry; stored items keep their taxonomy until they are re-mapped.",
		fields: []field{
			{tf: "category", api: "category", required: true, replace: true, desc: "The category path, for example `Trading Cards > Pokemon`."},
			{tf: "nodes", api: "nodes", kind: kJSON, required: true, desc: "JSON object (use jsonencode): node id to weight in (0, 1], at most 5 nodes. A node must be in the shared taxonomy and not sensitive, or be your own private/<key>/<value>."},
		},
		id:     func(v vals) string { return sv(v, "category") },
		fromID: func(id string) vals { return vals{"category": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "catalogs/category-map", url.Values{"search": {sv(v, "category")}, "limit": {"100"}}, "category", sv(v, "category"))
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			if err := put(ctx, c, sv(v, "category"), v["nodes"]); err != nil {
				return nil, err
			}
			return vals{"category": sv(v, "category"), "nodes": v["nodes"]}, nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return put(ctx, c, sv(v, "category"), nil)
		},
	}
}
