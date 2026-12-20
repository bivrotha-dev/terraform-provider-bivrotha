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

  shared_device_weight = 0.5
}
```

## Schema

### Arguments

- `priority` (List of String, Required) Methods in priority order: `network_handoff`, `contact_token`, `tenant_contact` (the same email or phone inside this organization; it never merges until listed), `account_id`, `external_id`, `property_id`.
- `limits` (String, Optional) JSON object of per-method link limits (`property_id`, `account_id`, `contact_token`, ...) and `accounts_per_property_id`, the most distinct accounts one anonymous id may be linked to: a further account is a conflict, not a link. Defaults to `{}`.
- `shared_device_weight` (Number, Optional) How much an anonymous event from a device that carried more than
  one account counts, 0 to 1. Defaults to `0.5`; `1` turns the discount off.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_identity_rules.this 'identity_rules'
```
