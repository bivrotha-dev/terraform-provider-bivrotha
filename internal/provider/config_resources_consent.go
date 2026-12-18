package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// CFG-6: the org-level consent kinds memberPolicy and preferenceCentre (sdk/cli/src/apply/kinds.ts).

func newMemberPolicyResource() resource.Resource {
	return &docResource{
		typ:        "member_policy",
		desc:       "The org's member policy (one per org): purposes it may process at all; events whose purposes fall outside it are dropped.",
		deleteNote: "The member policy is left as it is on destroy: clearing it would drop every event.",
		fields: []field{
			{tf: "allowed_purposes", api: "allowedPurposes", kind: kStrings, required: true, desc: "Purposes the org may process (any accepted spelling)."},
			{tf: "licensing", api: "licensing", kind: kBool, def: false, desc: "Whether the org licenses data to the network."},
		},
		id: func(vals) string { return "member_policy" },
		read: func(ctx context.Context, c *Client, _ vals) (vals, error) {
			var r vals
			return r, c.Do(ctx, http.MethodGet, "consent/member-policy", nil, nil, &r)
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{"orgId": c.Org, "allowedPurposes": v["allowedPurposes"], "licensing": v["licensing"]}
			return nil, c.Do(ctx, http.MethodPut, "consent/member-policy", nil, body, nil)
		},
	}
}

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
