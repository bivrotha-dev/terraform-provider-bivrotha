---
page_title: "bivrotha_connector_inbound Resource - bivrotha"
subcategory: ""
description: |-
  The inbound mapping of a signed-envelope source: rules by type, what to do with a type no rule takes, and whether the sender's person id is trusted.
---

# bivrotha_connector_inbound (Resource)

The inbound mapping of a signed-envelope source: rules by `<object>.<verb>` type, what to do with a type no rule takes, and whether the sender's person id is trusted. The source itself is registered with `bivrotha_connector_source`. Applies in place; destroying it removes the rules and sets `unmapped` to `drop`.

API: GET `/api/v1/connectors`, PATCH `/api/v1/connectors/{connector}/{sourceKey}`.

## Example Usage

```terraform
resource "bivrotha_connector_inbound" "partner" {
  connector  = "envelope"
  source_key = "w1"
  unmapped   = "keep"
  inbound = jsonencode({
    "user.password_reset" = { event = "password_reset" }
    "order.created"       = { event = "purchase", identify = true }
  })
}
```

## Schema

### Arguments

- `connector` (String, Required, forces replacement) A signed-envelope integration id from the catalog, or `envelope` for an organization's own catalog entry.
- `source_key` (String, Required, forces replacement) The source's key.
- `inbound` (String, Optional) Rules as JSON (use `jsonencode`): `<object>.<verb>` to `{event, identify?, traits?, interests?, preferences?}`, at most 200. A rule that is not listed is removed from the source.
- `unmapped` (String, Optional, default `drop`) `drop` counts and ignores a type no rule takes; `keep` stores it as the event `<object>_<verb>` with `attributes.source_type` and `attributes.unmapped`.
- `trust_person_id` (Boolean, Optional) `true`: `person.id` is the shared person key and the account id; `false`: it is scoped to this source. Left unset, the source keeps its setting.
- `reads` (List of String, Optional) Support chat integrations only: `["panel"]` lets the source read a person's panel with its own secret (`GET /v1/connectors/{entry}/panel`); an empty list turns the read off. Left unset, the source keeps its setting.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_connector_inbound.this '<connector>/<source_key>'
```
