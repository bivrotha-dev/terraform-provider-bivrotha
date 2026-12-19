package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newScimGroupMappingsResource() resource.Resource {
	return &docResource{
		typ: "scim_group_mappings",
		desc: "The org's SCIM group to role mappings (one per org): each IdP group name maps to a role, optionally at one " +
			"property and environment. The list replaces every stored mapping and is re-applied to the SCIM users.",
		deleteNote: "The mappings are left as they are on destroy: clearing them would change every provisioned user's role.",
		fields: []field{
			{tf: "group_mappings", api: "groupMappings", kind: kJSON, required: true,
				desc: "JSON list of {group, role, propertyId, environment} (use jsonencode). role is a built-in role other than owner, or custom:<name>."},
		},
		id: func(vals) string { return "scim_group_mappings" },
		read: func(ctx context.Context, c *Client, _ vals) (vals, error) {
			var r vals
			return r, c.Do(ctx, http.MethodGet, "scim/group-mappings", nil, nil, &r)
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			list := v["groupMappings"]
			if list == nil {
				list = []any{}
			}
			return nil, c.Do(ctx, http.MethodPut, "scim/group-mappings", nil, vals{"orgId": c.Org, "groupMappings": list}, nil)
		},
	}
}
