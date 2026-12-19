package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newCatalogResource() resource.Resource {
	put := func(ctx context.Context, c *Client, v vals) (vals, error) {
		return nil, c.Do(ctx, http.MethodPut, "catalogs", nil, vals{"name": v["name"], "description": sv(v, "description")}, nil)
	}
	return &docResource{
		typ:  "catalog",
		desc: "A named recommendation catalog (REC-4). Destroy deletes it with its items and feeds.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Catalog name (^[a-z0-9][a-z0-9_-]{0,63}$)."},
			{tf: "description", api: "description", def: "", desc: "What the catalog holds."},
		},
		id:     func(v vals) string { return sv(v, "name") },
		fromID: func(id string) vals { return vals{"name": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "catalogs", nil, "name", sv(v, "name"))
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) { return put(ctx, c, v) },
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "catalogs", q("name", sv(v, "name")), nil, nil)
		},
	}
}
