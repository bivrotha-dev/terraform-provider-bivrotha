package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newServiceAccountResource() resource.Resource {
	return &docResource{
		typ: "service_account",
		desc: "A service account: a non-person member (CI, an integration) with any role but owner. Its access tokens are not " +
			"managed here because they are shown once; mint and revoke them with the CLI or the API " +
			"(POST and DELETE /service-accounts/{id}/tokens).",
		deleteNote: "The service account was removed from the organization together with its tokens.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Display name, fixed at creation."},
			{tf: "role", api: "role", required: true, desc: "admin, analyst, developer, approver, viewer or custom:<name>; never owner."},
			{tf: "property_id", api: "propertyId", desc: "Limit the role to one property."},
			{tf: "environment", api: "environment", desc: "Limit the role to dev, staging or prod properties."},
			{tf: "purposes", api: "purposes", kind: kStrings, desc: "Limit the grant to these purposes (for example analytics)."},
			{tf: "collaboration_id", api: "collaborationId", desc: "Limit the grant to one data collaboration."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r vals
			err := c.Do(ctx, http.MethodGet, "service-accounts/"+url.PathEscape(sv(v, "$id")), nil, nil, &r)
			if isNotFound(err) {
				return nil, nil
			}
			return r, err
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			body := vals{"orgId": c.Org, "role": v["role"]}
			for _, k := range []string{"propertyId", "environment", "purposes", "collaborationId"} {
				if v[k] != nil {
					body[k] = v[k]
				} else if prior != nil {
					body[k] = nil // cleared in the configuration
				}
			}
			var out vals
			if prior != nil {
				err := c.Do(ctx, http.MethodPatch, "service-accounts/"+url.PathEscape(sv(prior, "$id")), nil, body, &out)
				return out, err
			}
			body["name"] = v["name"]
			err := c.Do(ctx, http.MethodPost, "service-accounts", nil, body, &out)
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "service-accounts/"+url.PathEscape(sv(v, "$id")), nil, nil, nil)
		},
	}
}
