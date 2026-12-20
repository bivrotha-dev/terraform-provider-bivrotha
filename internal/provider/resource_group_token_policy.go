package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newGroupTokenPolicyResource() resource.Resource {
	return &docResource{
		typ: "group_token_policy",
		desc: "What a group-bound read token (the edge's `POST /v1/group-tokens`) may see for the org (one per org). " +
			"Everything is closed by default: tokens off, no traits, counts under `min_count` shown as a band. " +
			"`revoked_before` set to a time revokes every token issued at or before it.",
		deleteNote: "Destroy turns group tokens off and keeps the rest of the policy.",
		fields: []field{
			{tf: "enabled", api: "enabled", kind: kBool, required: true, desc: "Servers may mint group tokens."},
			{tf: "group_traits", api: "groupTraits", kind: kStrings, desc: "Group traits a token may read."},
			{tf: "relationship_fields", api: "relationshipFields", kind: kStrings, desc: "Parts of a relationship read a token may see (default: every event-derived field)."},
			{tf: "relationship_traits", api: "relationshipTraits", kind: kStrings, desc: "Relationship trait keys a token may read."},
			{tf: "analytics_attrs", api: "analyticsAttrs", kind: kStrings, desc: "Event attributes a token's analytics may group or filter by."},
			{tf: "min_count", api: "minCount", kind: kNumber, def: float64(10), desc: "Counts under this are shown as a band, never as a value (1 to 1000)."},
			{tf: "max_ttl_seconds", api: "maxTtlSeconds", kind: kNumber, def: float64(3600), desc: "The longest lifetime a token may be minted with (60 to 86400)."},
			{tf: "revoked_before", api: "revokedBefore", def: "", desc: "RFC 3339 time: every token issued at or before it stops working. Empty keeps it unset."},
		},
		id: func(vals) string { return "group_token_policy" },
		read: func(ctx context.Context, c *Client, _ vals) (vals, error) {
			var r vals
			if err := c.Do(ctx, http.MethodGet, "group-tokens/policy", nil, nil, &r); err != nil {
				return nil, err
			}
			if r["revokedBefore"] == nil {
				r["revokedBefore"] = ""
			}
			return r, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{
				"orgId": c.Org, "enabled": v["enabled"], "groupTraits": v["groupTraits"],
				"relationshipTraits": v["relationshipTraits"], "analyticsAttrs": v["analyticsAttrs"],
				"minCount": v["minCount"], "maxTtlSeconds": v["maxTtlSeconds"],
			}
			if f, ok := v["relationshipFields"].([]any); ok && len(f) > 0 {
				body["relationshipFields"] = f
			}
			if t, _ := v["revokedBefore"].(string); t != "" {
				body["revokedBefore"] = t
			}
			return nil, c.Do(ctx, http.MethodPut, "group-tokens/policy", nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodPut, "group-tokens/policy", nil,
				vals{"orgId": c.Org, "enabled": false}, nil)
		},
	}
}
