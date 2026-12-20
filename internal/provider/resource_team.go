package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// A team (OP-27): people who hold roles together. The roles are bivrotha_team_grant resources.

func teamPath(id string) string { return "teams/" + url.PathEscape(id) }

// teamMemberIDs lists the user ids of a team detail row as it came from the API.
func teamMemberIDs(row vals) []any {
	ids := []any{}
	ms, _ := row["members"].([]any)
	for _, m := range ms {
		if mm, ok := m.(map[string]any); ok {
			ids = append(ids, mm["userId"])
		}
	}
	return ids
}

// stringSet turns a decoded list into a set of its string values.
func stringSet(l any) map[string]bool {
	out := map[string]bool{}
	xs, _ := l.([]any)
	for _, x := range xs {
		out[fmt.Sprint(x)] = true
	}
	return out
}

func newTeamResource() resource.Resource {
	return &docResource{
		typ: "team",
		desc: "A team (OP-27): a named group of people who hold roles together, usable without an identity provider. " +
			"Give it roles with bivrotha_team_grant: every person in the team holds them, in addition to what they hold " +
			"directly, from their next request, and loses them when they leave the team or the grant is removed. " +
			"A team is also the value of an owner-team label. A team the identity provider pushes (SCIM) cannot be " +
			"created, renamed or given people here; manage only its grants. Deleting a team that owns resources " +
			"fails with team_in_use until those are given to another team.",
		fields: []field{
			{tf: "name", api: "name", required: true, desc: "Unique in the organization without regard to case; also the value of owner-team labels. Renaming moves the labels along."},
			{tf: "description", api: "description", desc: "What the team is for."},
			{tf: "member_user_ids", api: "memberUserIds", kind: kStrings, desc: "Ids of the people in the team; each must already be a member of the organization. Leave unset to manage the people elsewhere."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var row vals
			err := c.Do(ctx, http.MethodGet, teamPath(sv(v, "$id")), nil, nil, &row)
			if isNotFound(err) {
				return nil, nil
			}
			if err != nil {
				return nil, err
			}
			row["memberUserIds"] = teamMemberIDs(row)
			return row, nil
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			var row vals
			if prior == nil {
				body := vals{"orgId": c.Org, "name": v["name"]}
				if v["description"] != nil {
					body["description"] = v["description"]
				}
				if err := c.Do(ctx, http.MethodPost, "teams", nil, body, &row); err != nil {
					return nil, err
				}
				v["$id"] = row["id"]
			} else {
				body := vals{"orgId": c.Org, "name": v["name"]}
				if v["description"] != nil {
					body["description"] = v["description"]
				}
				if err := c.Do(ctx, http.MethodPatch, teamPath(sv(prior, "$id")), nil, body, &row); err != nil {
					return nil, err
				}
			}
			if v["memberUserIds"] != nil {
				want := stringSet(v["memberUserIds"])
				have := stringSet(teamMemberIDs(row))
				id := sv(v, "$id")
				for u := range want {
					if !have[u] {
						if err := c.Do(ctx, http.MethodPost, teamPath(id)+"/members", nil, vals{"orgId": c.Org, "userId": u}, nil); err != nil {
							return nil, err
						}
					}
				}
				for u := range have {
					if !want[u] {
						if err := c.Do(ctx, http.MethodDelete, teamPath(id)+"/members/"+url.PathEscape(u), nil, nil, nil); err != nil {
							return nil, err
						}
					}
				}
				row["memberUserIds"] = v["memberUserIds"]
			} else {
				row["memberUserIds"] = teamMemberIDs(row)
			}
			return row, nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, teamPath(sv(v, "$id")), nil, nil, nil)
		},
	}
}
