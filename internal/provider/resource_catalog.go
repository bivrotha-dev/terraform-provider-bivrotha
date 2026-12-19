package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newCatalogResource() resource.Resource {
	put := func(ctx context.Context, c *Client, v vals) (vals, error) {
		return nil, c.Do(ctx, http.MethodPut, "catalogs", nil, without(vals{"name": v["name"], "description": sv(v, "description"), "vector": v["vector"]}), nil)
	}
	return &docResource{
		typ:  "catalog",
		desc: "A named recommendation catalog (REC-4). Destroy deletes it with its items and feeds.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Catalog name (^[a-z0-9][a-z0-9_-]{0,63}$)."},
			{tf: "description", api: "description", def: "", desc: "What the catalog holds."},
			{tf: "vector", api: "vector", kind: kJSON, desc: "Item vector space (MK-40) as JSON (use jsonencode): {name, dimensions (8-1024), metric (cosine, dot or l2)}. Changing it while items hold vectors is refused (409); clear them first with DELETE /catalogs/vectors. Removing this attribute from the configuration clears the declaration and every item vector (the items stay)."},
		},
		id:     func(v vals) string { return sv(v, "name") },
		fromID: func(id string) vals { return vals{"name": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			row, err := c.findIn(ctx, "catalogs", nil, "name", sv(v, "name"))
			// coverage is a count the API adds to the declaration: it is not config
			if vec, ok := row["vector"].(map[string]any); ok {
				delete(vec, "coverage")
			}
			return row, err
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			if _, err := put(ctx, c, v); err != nil {
				return nil, err
			}
			// PUT without vector keeps the declaration: removing it from config clears it (items stay)
			if v["vector"] == nil && prior["vector"] != nil {
				return nil, c.Do(ctx, http.MethodDelete, "catalogs/vectors", q("name", sv(v, "name")), nil, nil)
			}
			return nil, nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "catalogs", q("name", sv(v, "name")), nil, nil)
		},
	}
}
