package provider

import (
	"context"
	"net/http"
	"sort"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// consentKeyRows keeps one property's keys in the API's input shape with its defaults filled in,
// sorted by kid, so state compares stably.
func consentKeyRows(rows []any) []any {
	out := []any{}
	for _, r := range rows {
		m, ok := r.(map[string]any)
		if !ok {
			continue
		}
		use := sv(m, "use")
		if use == "" {
			use = "any"
		}
		out = append(out, map[string]any{
			"kid": m["kid"], "kty": "OKP", "crv": "Ed25519", "x": m["x"], "use": use,
			"notBefore": m["notBefore"], "notAfter": m["notAfter"], "label": m["label"],
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return sv(out[i].(map[string]any), "kid") < sv(out[j].(map[string]any), "kid")
	})
	return out
}

func newConsentSigningKeysResource() resource.Resource {
	put := func(ctx context.Context, c *Client, pid string, keys any) error {
		return c.Do(ctx, http.MethodPut, "consent/cmp-keys", nil, vals{"orgId": c.Org, "propertyId": pid, "keys": keys}, nil)
	}
	return &docResource{
		typ:  "consent_signing_keys",
		desc: "The consent signing keys of one property (CS-24): the public Ed25519 keys that verify its consent platform's webhooks and receipts and signed consent writes. The whole set; destroy removes it, so the deployment key applies again. Sensitive under an approval policy: prefer `bivrotha apply`, or set the provider's approval_id.",
		fields: []field{
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property id."},
			{tf: "keys", api: "keys", kind: kJSON, required: true, desc: "JSON list (at most 8) of public keys {kid, kty \"OKP\", crv \"Ed25519\", x (32-byte key, base64url), use (cmp|api|any), notBefore, notAfter, label}; give every field so it reads back equal. Never a private key."},
		},
		id:     func(v vals) string { return sv(v, "propertyId") },
		fromID: func(id string) vals { return vals{"propertyId": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r struct {
				Keys []any `json:"keys"`
			}
			pid := sv(v, "propertyId")
			if err := c.Do(ctx, http.MethodGet, "consent/cmp-keys", q("propertyId", pid), nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			keys := consentKeyRows(r.Keys)
			if len(keys) == 0 {
				return nil, nil
			}
			return vals{"propertyId": pid, "keys": keys}, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			return nil, put(ctx, c, sv(v, "propertyId"), v["keys"])
		},
		del: func(ctx context.Context, c *Client, v vals) error { return put(ctx, c, sv(v, "propertyId"), []any{}) },
	}
}
