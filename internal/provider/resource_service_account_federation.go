package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// A service account's workload identity federation: the issuer, audience and subject a pipeline's
// identity token must carry to be exchanged for a short-lived token (docs/guides/ci.md).

func federationPath(sa string) string {
	return "service-accounts/" + url.PathEscape(sa) + "/federations"
}

func newServiceAccountFederationResource() resource.Resource {
	return &docResource{
		typ: "service_account_federation",
		desc: "An identity a service account trusts: a token from this OpenID issuer, for this audience " +
			"and a subject matching the pattern, is exchanged for a short-lived token of the service " +
			"account, so a pipeline holds no stored secret. Every attribute forces replacement.",
		fields: []field{
			{tf: "service_account_id", api: "serviceAccountId", required: true, replace: true, desc: "The service account (see bivrotha service-accounts list)."},
			{tf: "issuer", api: "issuer", required: true, replace: true, desc: "The token issuer, an https URL; matched exactly against the token's iss."},
			{tf: "audience", api: "audience", required: true, replace: true, desc: "The audience the token is requested for; must be among the token's aud."},
			{tf: "subject_pattern", api: "subjectPattern", required: true, replace: true, desc: "Glob over the token's sub: * matches any run of characters, ? one."},
			{tf: "claim_conditions", api: "claimConditions", kind: kJSON, replace: true, desc: "JSON object (use jsonencode): claims of the token that must equal these values."},
			{tf: "max_ttl_seconds", api: "maxTtlSeconds", kind: kNumber, def: float64(900), replace: true, desc: "Lifetime of the exchanged token, 60 to 3600 seconds."},
		},
		id: func(v vals) string { return sv(v, "serviceAccountId") + "/" + sv(v, "id") },
		fromID: func(id string) vals {
			p := splitID(id, 2)
			return vals{"serviceAccountId": p[0], "id": p[1]}
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, federationPath(sv(v, "serviceAccountId")), nil, "id", sv(v, "id"))
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{}
			for _, k := range []string{"issuer", "audience", "subjectPattern", "claimConditions", "maxTtlSeconds"} {
				if v[k] != nil {
					body[k] = v[k]
				}
			}
			var out vals
			if err := c.Do(ctx, http.MethodPost, federationPath(sv(v, "serviceAccountId")), nil, body, &out); err != nil {
				return nil, err
			}
			v["id"] = out["id"]
			return out, nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, federationPath(sv(v, "serviceAccountId"))+"/"+url.PathEscape(sv(v, "id")), nil, nil, nil)
		},
	}
}
