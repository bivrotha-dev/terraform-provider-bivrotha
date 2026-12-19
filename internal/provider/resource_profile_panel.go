package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

var panelDefaults = vals{"include": []any{}, "traits": []any{}, "top": float64(5)}

func newProfilePanelResource() resource.Resource {
	put := func(ctx context.Context, c *Client, v vals) error {
		body := vals{"orgId": c.Org}
		for k, d := range panelDefaults {
			if x, ok := v[k]; ok && x != nil {
				body[k] = x
			} else {
				body[k] = d
			}
		}
		return c.Do(ctx, http.MethodPut, "profiles/panel/layout", nil, body, nil)
	}
	return &docResource{
		typ:  "profile_panel",
		desc: "The support panel layout (PF-16): which extra sections, trait keys and how many rows GET /profiles/panel answers when a call names none of its own. Destroy restores the plain panel.",
		fields: []field{
			{tf: "include", api: "include", kind: kStrings, desc: "Extra sections: computed, preferences, groups."},
			{tf: "traits", api: "traits", kind: kStrings, desc: "Up to 20 trait keys, answered under traits in this order."},
			{tf: "top", api: "top", kind: kNumber, def: float64(5), desc: "Rows of interests and last actions, 1 to 20."},
		},
		id: func(vals) string { return "profile_panel" },
		read: func(ctx context.Context, c *Client, _ vals) (vals, error) {
			var r vals
			return r, c.Do(ctx, http.MethodGet, "profiles/panel/layout", nil, nil, &r)
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) { return nil, put(ctx, c, v) },
		del:   func(ctx context.Context, c *Client, _ vals) error { return put(ctx, c, vals{}) },
	}
}
