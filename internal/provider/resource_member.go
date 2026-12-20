package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newMemberResource() resource.Resource {
	return &docResource{
		typ:  "member",
		desc: "A member's role grant (org-wide or for one property). The user must have signed up.",
		fields: []field{
			{tf: "email", api: "email", required: true, replace: true, desc: "User email."},
			{tf: "role", api: "role", required: true, desc: "owner, admin, analyst, developer, approver, viewer or billing."},
			{tf: "property_id", api: "propertyId", replace: true, desc: "Limit the grant to one property."},
			{tf: "environment", api: "environment", desc: "Limit the grant to dev, staging or prod properties."},
			{tf: "purposes", api: "purposes", kind: kStrings, desc: "Limit the grant to these purposes (for example analytics); it then reaches only resources that declare a purpose."},
			{tf: "collaboration_id", api: "collaborationId", desc: "Limit the grant to one data collaboration."},
			{tf: "include_child_orgs", api: "includeChildOrgs", kind: kBool, desc: "On a parent org (OP-101): the grant also applies in every child org of its billing group, now and for children linked later. Whole-org grants only."},
		},
		id: func(v vals) string {
			p := sv(v, "propertyId")
			if p == "" {
				p = "*"
			}
			return sv(v, "email") + "/" + p
		},
		fromID: func(id string) vals {
			p := splitID(id, 2)
			if p[1] == "*" {
				return vals{"email": p[0]}
			}
			return vals{"email": p[0], "propertyId": p[1]}
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var rows []vals
			if err := c.Do(ctx, http.MethodGet, "users", nil, nil, &rows); err != nil {
				return nil, err
			}
			for _, r := range rows {
				if sv(r, "email") == sv(v, "email") && sv(r, "propertyId") == sv(v, "propertyId") {
					return r, nil
				}
			}
			return nil, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{"orgId": c.Org, "email": v["email"], "role": v["role"]}
			for _, k := range []string{"propertyId", "environment", "purposes", "collaborationId", "includeChildOrgs"} {
				if v[k] != nil {
					body[k] = v[k]
				}
			}
			return nil, c.Do(ctx, http.MethodPost, "users", nil, body, nil)
		},
		// DELETE /users/{id} removes the person from the org (every scope) and answers 200 with what
		// became of their tokens and work (older servers: 204); both count as removed.
		del: func(ctx context.Context, c *Client, v vals) error {
			var rows []vals
			if err := c.Do(ctx, http.MethodGet, "users", nil, nil, &rows); err != nil {
				return err
			}
			var id string
			held := 0
			for _, r := range rows {
				if sv(r, "email") == sv(v, "email") {
					held++
					id = sv(r, "userId")
				}
			}
			if held == 0 {
				return nil
			}
			if held > 1 {
				return fmt.Errorf("%s holds %d grants in the organization and the API removes a member with all of them; remove the other grants from the configuration first or remove the member in the dashboard", sv(v, "email"), held)
			}
			return c.Do(ctx, http.MethodDelete, "users/"+url.PathEscape(id), nil, nil, nil)
		},
	}
}
