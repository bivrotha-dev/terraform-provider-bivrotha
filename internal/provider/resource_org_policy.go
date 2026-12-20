package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// policyLimits are the fields of the security policy that are a number or nothing: leaving one out of
// the configuration clears the limit (the API's null), so a removed attribute is not silently kept.
var policyLimits = []string{"maxKeyLifetimeDays", "maxTokenLifetimeDays", "sessionMaxHours", "sessionIdleMinutes"}

// orgPolicyBody is the PUT /security-policy body for the configured values: every field is sent, limits
// that are not configured as null and an unset allow list as [].
func orgPolicyBody(org string, v vals) vals {
	body := vals{"orgId": org}
	for _, k := range policyLimits {
		body[k] = v[k]
	}
	allowed := v["allowedIps"]
	if allowed == nil {
		allowed = []any{}
	}
	body["allowedIps"] = allowed
	for _, k := range []string{"requireMfa", "ssoTokenPolicy"} {
		if v[k] != nil {
			body[k] = v[k]
		}
	}
	return body
}

func newOrgPolicyResource() resource.Resource {
	return &docResource{
		typ: "org_policy",
		desc: "The org's sign-in and credential policy (one per org): require a second factor, the longest dashboard session and its idle limit, " +
			"the longest life of keys and tokens, the allowed source addresses, and whether people signed in through the identity provider may create tokens.",
		deleteNote: "The policy is left as it is on destroy: clearing it would lift every rule at once.",
		fields: []field{
			{tf: "require_mfa", api: "requireMfa", kind: kBool, def: false, desc: "Dashboard sessions opened with a password need a second factor (401 mfa_required until they have one)."},
			{tf: "session_max_hours", api: "sessionMaxHours", kind: kNumber, desc: "A dashboard session older than this many hours (1 to 168) is refused; unset keeps the 7-day default."},
			{tf: "session_idle_minutes", api: "sessionIdleMinutes", kind: kNumber, desc: "A dashboard session unused for this many minutes (5 to 1440) is refused; unset means no idle limit."},
			{tf: "max_key_lifetime_days", api: "maxKeyLifetimeDays", kind: kNumber, desc: "Longest life of an API key, in days (1 to 365); unset means no org limit."},
			{tf: "max_token_lifetime_days", api: "maxTokenLifetimeDays", kind: kNumber, desc: "Longest life of personal, service-account, agent and SCIM tokens, in days (1 to 365); unset means no org limit."},
			{tf: "allowed_ips", api: "allowedIps", kind: kStrings, desc: "Addresses (IPv4, IPv6 or CIDR, at most 50) that may use a credential or the dashboard for this org; empty means anywhere."},
			{tf: "sso_token_policy", api: "ssoTokenPolicy", kind: kString, def: "allow", desc: "allow or deny: whether people signed in through the identity provider may create tokens."},
		},
		id: func(vals) string { return "org_policy" },
		read: func(ctx context.Context, c *Client, _ vals) (vals, error) {
			var r vals
			return r, c.Do(ctx, http.MethodGet, "security-policy", q("orgId", c.Org), nil, &r)
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			return nil, c.Do(ctx, http.MethodPut, "security-policy", nil, orgPolicyBody(c.Org, v), nil)
		},
	}
}
