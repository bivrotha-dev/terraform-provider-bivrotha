package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newHandoffResource() resource.Resource {
	put := func(ctx context.Context, c *Client, pid string, on bool, scope string) error {
		body := vals{"orgId": c.Org, "propertyId": pid, "enabled": on}
		if scope != "" {
			body["scope"] = scope
		}
		return c.Do(ctx, http.MethodPut, "handoff", nil, body, nil)
	}
	return &docResource{
		typ:  "handoff",
		desc: "Network-ID handoff for a property (the network sharing switch). Destroy turns it off.",
		fields: []field{
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property id."},
			{tf: "enabled", api: "enabled", kind: kBool, required: true, desc: "Handoff on or off."},
			{tf: "scope", api: "scope", def: "org", desc: "How far tokens travel: org (other properties of this org, the default) or network (also another org's property that has scope network, both in sharing mode network or collab)."},
		},
		id:     func(v vals) string { return sv(v, "propertyId") },
		fromID: func(id string) vals { return vals{"propertyId": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "handoff", nil, "propertyId", sv(v, "propertyId"))
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			on, _ := v["enabled"].(bool)
			return nil, put(ctx, c, sv(v, "propertyId"), on, sv(v, "scope"))
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return put(ctx, c, sv(v, "propertyId"), false, sv(v, "scope"))
		},
	}
}
