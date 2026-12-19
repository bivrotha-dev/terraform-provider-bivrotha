package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newConsentScopeResource() resource.Resource {
	return &docResource{
		typ:        "consent_scope",
		desc:       "Where an answer holds when a consent write names no scope (CS-13): property (the property it was written on) or org (every property of the org). One per org. Sensitive under an approval policy: prefer `bivrotha apply`, or set the provider's approval_id.",
		deleteNote: "The default scope is left as it is on destroy: a write that names no scope would change meaning.",
		fields: []field{
			{tf: "default_scope", api: "defaultScope", required: true, desc: "property or org. New orgs start on property; orgs that existed before the setting stay on org."},
		},
		id: func(vals) string { return "consent_scope" },
		read: func(ctx context.Context, c *Client, _ vals) (vals, error) {
			var r struct {
				DefaultScope string `json:"defaultScope"`
			}
			if err := c.Do(ctx, http.MethodGet, "consent/settings", nil, nil, &r); err != nil {
				return nil, err
			}
			return vals{"defaultScope": orDefault(r.DefaultScope, "org")}, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{"orgId": c.Org, "defaultScope": v["defaultScope"]}
			return nil, c.Do(ctx, http.MethodPut, "consent/settings", nil, body, nil)
		},
	}
}
