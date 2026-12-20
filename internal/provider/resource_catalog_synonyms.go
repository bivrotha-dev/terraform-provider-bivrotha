package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// RC-41: one synonym of the organisation's catalogs (PUT /catalogs/synonyms is a batch of terms;
// this resource writes the one term it owns and a null for it on destroy).
func newCatalogSynonymsResource() resource.Resource {
	put := func(ctx context.Context, c *Client, term string, expands any) error {
		return c.Do(ctx, http.MethodPut, "catalogs/synonyms", nil, vals{term: expands}, nil)
	}
	return &docResource{
		typ:  "catalog_synonyms",
		desc: "One synonym of the organisation's catalogs (RC-41): when an item's title, category, brand or attribute holds every word of the term, the words of its expansions count too when the item is mapped. Expansions do not chain. Destroy deletes the synonym.",
		fields: []field{
			{tf: "term", api: "term", required: true, replace: true, desc: "The term, in lower case, 1-64 characters."},
			{tf: "expands_to", api: "expandsTo", kind: kStrings, required: true, desc: "1-10 terms of 1-64 characters each."},
		},
		id:     func(v vals) string { return sv(v, "term") },
		fromID: func(id string) vals { return vals{"term": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "catalogs/synonyms", url.Values{"search": {sv(v, "term")}, "limit": {"100"}}, "term", sv(v, "term"))
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			if err := put(ctx, c, sv(v, "term"), v["expandsTo"]); err != nil {
				return nil, err
			}
			return vals{"term": sv(v, "term"), "expandsTo": v["expandsTo"]}, nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return put(ctx, c, sv(v, "term"), nil)
		},
	}
}
