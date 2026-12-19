---
page_title: "bivrotha_consent_signing_keys Resource - bivrotha"
subcategory: ""
description: |-
  The consent signing keys of one property (CS-24): the public Ed25519 keys that verify its consent platform's webhooks and receipts and signed consent writes. The whole set; destroy removes it, so the deployment key applies again. Sensitive under an approval policy: set the provider's `approval_id` to an approved request (or use `bivrotha apply`).
---

# bivrotha_consent_signing_keys (Resource)

The consent signing keys of one property (CS-24): the public Ed25519 keys that verify its consent platform's webhooks and receipts and signed consent writes. The whole set; destroy removes it, so the deployment key applies again. Sensitive under an approval policy: set the provider's `approval_id` to an approved request (or use `bivrotha apply`).

API: GET/PUT `/api/v1/consent/cmp-keys`.

## Example Usage

```terraform
resource "bivrotha_consent_signing_keys" "shop" {
  property_id = bivrotha_property.shop.id
  keys = jsonencode([
    { kid = "cmp-2026-01", kty = "OKP", crv = "Ed25519", x = "11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo", use = "cmp", notBefore = null, notAfter = null, label = "consent platform" },
  ])
}
```

## Schema

### Arguments

- `property_id` (String, Required, forces replacement)
- `keys` (String (JSON), Required. At most 8 public keys; give every field of each key so it reads back equal. Never a private key.)

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_consent_signing_keys.this '<property_id>'
```
