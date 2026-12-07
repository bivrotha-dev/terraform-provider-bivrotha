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
- `json_schema` (String, Required) JSON Schema object, use `jsonencode`.
- `default_sharing` (String, Optional) `private` (default) or `network`.

### Read-Only

- `id` (String) Same as `event_name`.
- `version` (Number) Latest version.
- `status` (String)

## Import

Import by the event name:

```shell
terraform import bivrotha_schema.example <event_name>
```
