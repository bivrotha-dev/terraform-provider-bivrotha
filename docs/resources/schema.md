---
page_title: "bivrotha_schema Resource - bivrotha"
subcategory: ""
description: |-
  An event schema. Each change publishes a new version. Destroy removes every version of the event's schema and its mappings.
---

# bivrotha_schema (Resource)

An event schema. Each change publishes a new version. Destroy removes every version of the event's schema and its mappings.

API: PUT `/api/v1/schemas`, GET `/api/v1/schemas?event=`.

## Example Usage

```terraform
resource "bivrotha_schema" "order_placed" {
  event_name = "order.placed"
  json_schema = jsonencode({
    type       = "object"
    required   = ["order_id"]
    properties = { order_id = { type = "string" }, total = { type = "number" } }
  })
}
```

## Schema

### Arguments

- `event_name` (String, Required, forces replacement) Snake/dot case event name.
- `property_id` (String, Optional, forces replacement) The property this schema is for (EV-57).
  Unset: org-wide. A property's own schema of an event replaces the org's for that property and has
  its own versions; destroying it removes only its own.
- `json_schema` (String, Required) JSON Schema object, use `jsonencode`. A top-level money property
  feeds a named revenue stream with `x-bv-revenue = { stream = "gmv" }`, e.g.
  `total = { type = "object", "x-bv-type" = "money", "x-bv-revenue" = { stream = "gmv" } }`; the stream is one of
  `revenue`, `gmv`, `fees`, `tax`, `shipping`, `payout`, `refund`, `platform_revenue`, `credit`.
  Moving a field to another stream is a breaking (major) change.
- `default_sharing` (String, Optional) `private` (default) or `network`.
- `interest_context` (String, Optional) How events of this name build interests: `buy`, `sell`, `source` or `none`. Unset keeps the vocabulary default (`buy` for an unknown name). `sell` and `source` interests are kept apart from the person's own taste and never shared.

### Read-Only

- `id` (String) Same as `event_name`, or `<property_id>/<event_name>` for a property's schema.
- `version` (Number) Latest version.
- `status` (String)

## Import

Import by the event name:

```shell
terraform import bivrotha_schema.example <event_name>
terraform import bivrotha_schema.on_shop <property_id>/<event_name>
```
