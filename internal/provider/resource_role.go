package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newRoleResource() resource.Resource {
	return &docResource{
		typ:  "role",
		desc: "A custom role (CS-51): a named set of permissions a member or service account can hold as `custom:<name>`. Sensitive (DX-68): an approval is needed when the org gates roles. Destroy deletes the role; the API refuses while it is assigned.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Role name; members hold it as `custom:<name>`. Changing it recreates the role."},
			{tf: "description", api: "description", def: "", desc: "Free text."},
			{tf: "permissions", api: "permissions", kind: kStrings, required: true, desc: "Permission names (e.g. `data.read`)."},
		},
		id:     func(v vals) string { return sv(v, "name") },
		fromID: func(id string) vals { return vals{"name": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r struct {
				Roles []vals `json:"roles"`
			}
			if err := c.Do(ctx, http.MethodGet, "roles", nil, nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			for _, row := range r.Roles {
				if sv(row, "name") == "custom:"+sv(v, "name") || sv(row, "name") == sv(v, "name") {
					row["name"] = sv(v, "name")
					return row, nil
				}
			}
			return nil, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := without(v)
			body["orgId"] = c.Org
			return nil, c.Do(ctx, http.MethodPost, "roles", nil, body, nil) // POST replaces a role of the name
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "roles/"+url.PathEscape(sv(v, "name")), nil, nil, nil)
		},
	}
}
