package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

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
