package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

var brandingDefaults = vals{"title": nil, "logoUrl": nil, "accent": nil, "background": nil, "text": nil, "theme": "auto", "frameAncestors": []any{}}

func newPreferenceCentreResource() resource.Resource {
	put := func(ctx context.Context, c *Client, v vals) error {
		body := vals{"orgId": c.Org}
		for k, d := range brandingDefaults {
			if x, ok := v[k]; ok && x != nil {
				body[k] = x
			} else {
				body[k] = d
			}
		}
		return c.Do(ctx, http.MethodPut, "consent/preference-centre", nil, body, nil)
	}
	return &docResource{
		typ:  "preference_centre",
		desc: "Branding of the org's hosted preference centre (PREF-4) and the origins that may frame it. Destroy restores the default branding.",
		fields: []field{
			{tf: "title", api: "title", desc: "Page title."},
			{tf: "logo_url", api: "logoUrl", desc: "https logo URL."},
			{tf: "accent", api: "accent", desc: "Accent colour (#rrggbb)."},
			{tf: "background", api: "background", desc: "Background colour (#rrggbb)."},
			{tf: "text", api: "text", desc: "Text colour (#rrggbb)."},
			{tf: "theme", api: "theme", def: "auto", desc: "light, dark or auto."},
			{tf: "frame_ancestors", api: "frameAncestors", kind: kStrings, desc: "https origins allowed to frame the page."},
		},
		id: func(vals) string { return "preference_centre" },
		read: func(ctx context.Context, c *Client, _ vals) (vals, error) {
			var r vals
			return r, c.Do(ctx, http.MethodGet, "consent/preference-centre", nil, nil, &r)
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) { return nil, put(ctx, c, v) },
		del:   func(ctx context.Context, c *Client, _ vals) error { return put(ctx, c, vals{}) },
	}
}
