---
page_title: "bivrotha_audience Resource - bivrotha"
subcategory: ""
description: |-
  An audience (segment) definition.
---

# bivrotha_audience (Resource)

An audience (segment) definition.

API: POST/GET `/api/v1/audiences`, PUT/DELETE `/api/v1/audiences/{id}`.

## Example Usage

```terraform
resource "bivrotha_audience" "buyers" {
  name       = "recent-buyers"
  definition = jsonencode({ event = "order.placed", within_days = 30 })
  purpose    = "analytics"
  k_min      = 50
}
```

## Schema

### Arguments

- `name` (String, Required) Unique name.
- `definition` (String, Optional) JSON object, use `jsonencode`. Defaults to `{}`.
- `purpose` (String, Optional) Defaults to `analytics`.
- `k_min` (Number, Optional) Minimum audience size. Defaults to 50.

### Read-Only

- `id` (String) Audience id.

## Import

Import by the audience id:

```shell
terraform import bivrotha_audience.example <id>
```
