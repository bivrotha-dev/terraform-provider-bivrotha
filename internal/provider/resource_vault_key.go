package provider

import (
	"context"
	"net/http"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// newVaultKeyResource is the org's customer-managed vault key (CS-63, Enterprise): one per org.
func newVaultKeyResource() resource.Resource {
	return &docResource{
		typ:        "vault_key",
		desc:       "The org's own vault key (Enterprise, one per org): the key your emails and phone numbers are sealed under, held by your key service. The vault posts a data key to `wrap_url` and gets it back through `unwrap_url`; every apply wraps and unwraps a test key first and saves nothing when that fails. The credential is sealed on save and never read back. Destroy revokes the key: new contact identifiers then fail closed with 503 `vault_key_unavailable` until a key is saved again; identifiers already sealed under it stay unreadable until it is.",
		deleteNote: "Destroy revokes the key; it does not return the org to the platform keyring (`bivrotha security vault-key revoke --release` does, once no identifier is sealed under the key).",
		fields: []field{
			{tf: "wrap_url", api: "wrapUrl", required: true, desc: "https URL of your key service's wrap call: POST {keyRef, key} answers {wrapped}."},
			{tf: "unwrap_url", api: "unwrapUrl", required: true, desc: "https URL of your key service's unwrap call: POST {keyRef, wrapped} answers {key}."},
			{tf: "credential", api: "credential", required: true, sensitive: true, writeOnly: true, desc: "A bearer token, or a PEM bundle (client certificate and private key) for mutual TLS. Sealed on save, never returned."},
			{tf: "key_ref", api: "keyRef", desc: "Your name for the key, sent to the key service with every call."},
			{tf: "generation", api: "generation", computed: true, desc: "Which save this is; a new save is a new generation and older identifiers stay readable."},
			{tf: "status", api: "status", computed: true, desc: "active, unavailable (the last unwrap failed) or revoked."},
		},
		id: func(vals) string { return "vault_key" },
		read: func(ctx context.Context, c *Client, _ vals) (vals, error) {
			var r vals
			if err := c.Do(ctx, http.MethodGet, "security/vault-key", nil, nil, &r); err != nil {
				return nil, err
			}
			if r["status"] == "none" {
				return nil, nil
			}
			if g, ok := r["generation"].(float64); ok {
				r["generation"] = strconv.FormatInt(int64(g), 10)
			}
			return r, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{"orgId": c.Org, "wrapUrl": v["wrapUrl"], "unwrapUrl": v["unwrapUrl"], "credential": v["credential"]}
			if k, ok := v["keyRef"]; ok && k != "" {
				body["keyRef"] = k
			}
			return nil, c.Do(ctx, http.MethodPut, "security/vault-key", nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, _ vals) error {
			return c.Do(ctx, http.MethodDelete, "security/vault-key", nil, nil, nil)
		},
	}
}
