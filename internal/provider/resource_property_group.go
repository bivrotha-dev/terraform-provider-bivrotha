package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// A property group (OP-102): a named label selector over the organisation's properties. Name, selector and
// isolation change in place (PATCH); the API refuses a change that would move a property that already holds
// events into another identity space (409 group_has_profiles).
func newPropertyGroupResource() resource.Resource {
	return &docResource{
		typ: "property_group",
		desc: "A property group: a named label selector over the organisation's properties (for example " +
			"brand=acme). Its members follow the properties' labels. A member, invitation, service account or SCIM " +
			"mapping can be limited to the group, usage and alert channels can be split or filtered by it, and with " +
			"isolate_profiles it is an identity space: the same person on two groups is two profiles. Changing " +
			"isolation, or a selector that moves a property that already holds events, is refused (group_has_profiles).",
		fields: []field{
			{tf: "name", api: "name", required: true, desc: "Group name, unique in the organisation."},
			{tf: "selector", api: "selector", required: true, desc: "Label selector over properties: key=value, key!=value, key, !key, joined with commas (and)."},
			{tf: "isolate_profiles", api: "isolateProfiles", kind: kBool, def: false, desc: "True makes the group's properties one identity space: its profiles are never merged with another group's and network linking is off for them."},
			{tf: "identity_space", api: "identitySpace", computed: true, desc: "The id of the identity space (the group's id) when isolate_profiles is true."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "property-groups", nil, "id", sv(v, "$id"))
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			var out vals
			if prior != nil {
				err := c.Do(ctx, http.MethodPatch, "property-groups/"+sv(prior, "$id"), nil,
					vals{"name": v["name"], "selector": v["selector"], "isolateProfiles": v["isolateProfiles"]}, &out)
				return out, err
			}
			err := c.Do(ctx, http.MethodPost, "property-groups", nil, without(v), &out)
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "property-groups/"+sv(v, "$id"), nil, nil, nil)
		},
	}
}
