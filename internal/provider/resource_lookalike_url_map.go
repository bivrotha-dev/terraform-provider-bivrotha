package provider

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// RC-98: the org's URL map for lookalike landing pages, over /api/v1/lookalike/url-map.

// lookalikeURLMapMaxRules is the most rules the API and the engine hold.
const lookalikeURLMapMaxRules = 200

func newLookalikeURLMapResource() resource.Resource {
	put := func(ctx context.Context, c *Client, rules any) error {
		return c.Do(ctx, http.MethodPut, "lookalike/url-map", nil, vals{"rules": rules}, nil)
	}
	return &docResource{
		typ: "lookalike_url_map",
		desc: "The org's URL map for lookalike landing pages (one per org): rules that turn a landing URL into a " +
			"category, an item or an owner, the first match winning. Destroy removes the map.",
		fields: []field{
			{tf: "rules", api: "rules", kind: kJSON, required: true, desc: "JSON list of at most 200 rules, e.g. jsonencode([{pattern = \"/c/{category}/*\"}, {pattern = \"/listing/{itemId}\"}, {pattern = \"/sale/*\", category = \"lifestyle\"}]). A pattern is a path of literal segments, the captures {category}, {itemId} and {owner} (once each) and a final * for the rest; give a fixed category instead of {category}. No host, no query."},
		},
		id: func(vals) string { return "lookalike_url_map" },
		read: func(ctx context.Context, c *Client, _ vals) (vals, error) {
			var r vals
			return r, c.Do(ctx, http.MethodGet, "lookalike/url-map", nil, nil, &r)
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			rules, ok := v["rules"].([]any)
			if !ok {
				return nil, fmt.Errorf("rules must be a JSON list of {pattern, category?}")
			}
			if len(rules) > lookalikeURLMapMaxRules {
				return nil, fmt.Errorf("rules holds %d rules, at most %d", len(rules), lookalikeURLMapMaxRules)
			}
			return nil, put(ctx, c, rules)
		},
		del: func(ctx context.Context, c *Client, _ vals) error {
			return put(ctx, c, []any{})
		},
	}
}
