---
page_title: "bivrotha_handoff Resource - bivrotha"
subcategory: ""
description: |-
  Network-ID handoff for a property. This is the network sharing switch, and destroy turns it off. Under an approval policy, prefer `net apply`, which enforces approvals.
---

# bivrotha_handoff (Resource)

Network-ID handoff for a property. This is the network sharing switch, and destroy turns it off. Under an approval policy, prefer `net apply`, which enforces approvals.

API: GET/PUT `/api/v1/handoff`.

## Example Usage

```terraform
resource "bivrotha_handoff" "shop" {
  property_id = bivrotha_property.shop.id
  enabled     = true
}
```

## Schema

### Arguments

- `property_id` (String, Required, forces replacement)
- `enabled` (Bool, Required)

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_handoff.this '<property_id>'
```
