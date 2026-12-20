package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// newCompletenessSetResource is a computed trait of agg "completeness" (PF-120): the share of a list of
// aspects a person has an answer for, returned in the profile's completeness section.
func newCompletenessSetResource() resource.Resource {
	return &docResource{
		typ:  "completeness_set",
		desc: "A completeness set (PF-120): the share, 0 to 1, of a list of aspects a person has an answer for (a value, or marked unknown), returned in the profile's completeness section and usable in audiences as a computed trait.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Set name (^[a-z][a-z0-9_]{0,63}$)."},
			{tf: "aspects", api: "aspects", kind: kStrings, required: true, desc: "Aspect keys the set scores, 1 to 50 (for example apparel.top_size_alpha)."},
		},
		id:     func(v vals) string { return sv(v, "name") },
		fromID: func(id string) vals { return vals{"name": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			row, err := c.findIn(ctx, "computed-traits", nil, "name", sv(v, "name"))
			if err != nil || row == nil || sv(row, "agg") != "completeness" {
				return nil, err
			}
			return row, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := without(v)
			body["agg"] = "completeness"
			return nil, c.Do(ctx, http.MethodPut, "computed-traits", nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "computed-traits", q("name", sv(v, "name")), nil, nil)
		},
	}
}
