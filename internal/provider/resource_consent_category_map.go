package provider

import (
	"context"
	"net/http"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// categoryMapOf keeps the map as the API stores it (lower-cased categories); the JSON field is
// compared as a document, so key order does not matter.
func categoryMapOf(m any) map[string]any {
	in, _ := m.(map[string]any)
	out := map[string]any{}
	for k, v := range in {
		out[strings.ToLower(strings.TrimSpace(k))] = v
	}
	return out
}

func newConsentCategoryMapResource() resource.Resource {
	put := func(ctx context.Context, c *Client, pid string, m any) error {
		return c.Do(ctx, http.MethodPut, "consent/settings", nil, vals{"orgId": c.Org, "propertyId": pid, "categoryMap": m}, nil)
	}
	return &docResource{
		typ:  "consent_category_map",
		desc: "The category map of one property (CS-25): a consent platform's own category names to the purposes or consent scopes they stand for. Destroy removes it. `bivrotha_consent_settings` carries regions only and does not carry the map; this resource does. Sensitive under an approval policy: prefer `bivrotha apply`, or set the provider's approval_id.",
		fields: []field{
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property id."},
			{tf: "category_map", api: "categoryMap", kind: kJSON, required: true, desc: "JSON object: category name to a list of purposes or consent scopes ([] = strictly necessary, ignored). At most 64 categories of at most 8 targets; security is refused."},
		},
		id:     func(v vals) string { return sv(v, "propertyId") },
		fromID: func(id string) vals { return vals{"propertyId": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r struct {
				CategoryMap map[string]any `json:"categoryMap"`
			}
			pid := sv(v, "propertyId")
			if err := c.Do(ctx, http.MethodGet, "consent/settings", q("propertyId", pid), nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			if len(r.CategoryMap) == 0 {
				return nil, nil
			}
			return vals{"propertyId": pid, "categoryMap": categoryMapOf(r.CategoryMap)}, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			return nil, put(ctx, c, sv(v, "propertyId"), v["categoryMap"])
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return put(ctx, c, sv(v, "propertyId"), map[string]any{})
		},
	}
}
