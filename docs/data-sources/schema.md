---
page_title: "bivrotha_schema Data Source - bivrotha"
subcategory: ""
description: |-
  Reads the latest version of an event schema.
---

# bivrotha_schema (Data Source)

Reads the latest version of an event schema.

## Example Usage

```terraform
data "bivrotha_schema" "order_placed" {
  event_name = "order.placed"
}
```

## Schema

### Arguments

- `event_name` (String, Required)

### Read-Only

- `id`, `json_schema`, `default_sharing`, `interest_context`, `status` (String); `version` (Number)
