package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func teamGrantsPath(team string) string { return teamPath(team) + "/grants" }

func newTeamGrantResource() resource.Resource {
	return &docResource{
		typ: "team_grant",
		desc: "A role a team holds (OP-27), optionally limited to one property and environment. Every person in the " +
			"team holds it from their next request. The role is never owner, and the token that applies it must " +
			"itself hold every permission of the role organization-wide. Every attribute forces replacement. " +
			"A grant a SCIM group gets from being named after a role is not managed here.",
		fields: []field{
			{tf: "team_id", api: "teamId", required: true, replace: true, desc: "The team (see bivrotha_team)."},
			{tf: "role", api: "role", required: true, replace: true, desc: "admin, analyst, developer, approver, viewer, billing or custom:<name>; never owner."},
			{tf: "property_id", api: "propertyId", replace: true, desc: "Limit the role to one property; unset = every property."},
			{tf: "environment", api: "environment", replace: true, desc: "Limit the role to properties of dev, staging or prod; unset = all."},
		},
		id: func(v vals) string { return sv(v, "teamId") + "/" + sv(v, "id") },
		fromID: func(id string) vals {
			p := splitID(id, 2)
			return vals{"teamId": p[0], "id": p[1]}
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, teamGrantsPath(sv(v, "teamId")), nil, "id", sv(v, "id"))
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{"orgId": c.Org, "role": v["role"]}
			for _, k := range []string{"propertyId", "environment"} {
				if v[k] != nil {
					body[k] = v[k]
				}
			}
			var out vals
			if err := c.Do(ctx, http.MethodPost, teamGrantsPath(sv(v, "teamId")), nil, body, &out); err != nil {
				return nil, err
			}
			v["id"] = out["id"]
			return out, nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, teamGrantsPath(sv(v, "teamId"))+"/"+url.PathEscape(sv(v, "id")), nil, nil, nil)
		},
	}
}
