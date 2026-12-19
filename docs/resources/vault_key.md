---
page_title: "bivrotha_vault_key Resource - bivrotha"
subcategory: ""
---

# bivrotha_vault_key (Resource)

The org's own vault key (Enterprise, one per org): the key your emails and phone numbers are sealed under, held by your key service. The vault posts a data key to `wrap_url` and gets it back through `unwrap_url`; every apply wraps and unwraps a test key first and saves nothing when that fails. The credential is sealed on save and never read back. Destroy revokes the key: new contact identifiers then fail closed with 503 `vault_key_unavailable` until a key is saved again; identifiers already sealed under it stay unreadable until it is.
API: GET/PUT/DELETE `/api/v1/security/vault-key`.

Destroy revokes the key; it does not return the org to the platform keyring (`bivrotha security vault-key revoke --release` does, once no identifier is sealed under the key).

## Example Usage

```terraform
resource "bivrotha_vault_key" "this" {
  wrap_url   = "https://keys.example.com/v1/wrap"
  unwrap_url = "https://keys.example.com/v1/unwrap"
  key_ref    = "prod-2026"
  # a bearer token, or a PEM bundle (certificate and private key) for mutual TLS
  credential = var.key_service_token
}
```

## Schema

- `wrap_url` (String, required) https URL of your key service's wrap call: POST {keyRef, key} answers {wrapped}.
- `unwrap_url` (String, required) https URL of your key service's unwrap call: POST {keyRef, wrapped} answers {key}.
- `credential` (String, required, sensitive) A bearer token, or a PEM bundle (client certificate and private key) for mutual TLS. Sealed on save, never returned.
- `key_ref` (String) Your name for the key, sent to the key service with every call.
- `generation` (String, read-only) Which save this is; a new save is a new generation and older identifiers stay readable.
- `status` (String, read-only) active, unavailable (the last unwrap failed) or revoked.
