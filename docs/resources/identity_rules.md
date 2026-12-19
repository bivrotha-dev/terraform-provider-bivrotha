---
page_title: "bivrotha_identity_rules Resource - bivrotha"
subcategory: ""
description: |-
  The org's identity resolution rules. There is one per org, and each change saves a new version that applies to future observations. Destroy leaves the last version active.
---

# bivrotha_identity_rules (Resource)

The org's identity resolution rules. There is one per org, and each change saves a new version that applies to future observations. Destroy leaves the last version active.

API: GET/POST `/api/v1/identity/rules`.

## Example Usage

```terraform
resource "bivrotha_identity_rules" "this" {
  priority = ["account_id", "contact_token", "network_handoff", "property_id"]
  limits   = jsonencode({ contact_token = 5 })
}
```

## Schema

### Arguments

- `priority` (List of String, Required) Methods in priority order: `network_handoff`, `contact_token`, `tenant_contact` (the same email or phone inside this organization; it never merges until listed), `account_id`, `external_id`, `property_id`.
- `limits` (String, Optional) JSON object of per-method link limits (`property_id`, `account_id`, `contact_token`, ...) and `accounts_per_property_id`, the most distinct accounts one anonymous id may be linked to: a further account is a conflict, not a link. Defaults to `{}`.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_identity_rules.this 'identity_rules'
```
