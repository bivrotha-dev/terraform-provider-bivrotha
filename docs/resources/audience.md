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
  definition = jsonencode({ version = 2, root = { op = "leaf", predicate = { type = "event", name = "order.placed", where = [], op = "gte", count = 1, window_days = 30 } } })
  purpose    = "analytics"
  usage      = "export"
  k_min      = 50
}
```

## Schema

### Arguments

- `name` (String, Required) Unique name.
- `definition` (String, Required) Audience definition v2 as JSON, use `jsonencode`. JSON Schema: `GET /api/v1/audiences/schema`.
- `purpose` (String, Optional) Defaults to `analytics`.
- `usage` (String, Optional) `first_party`, `export`, `advertising` or `network`. Defaults to `export`. Only `first_party` allows `k_min` below 50.
- `k_min` (Number, Optional) Minimum audience size. Defaults to 50.

### Read-Only

- `dashboard_url` (String) Absolute dashboard URL of this resource. Read-only.
- `id` (String) Audience id.

## Import

Import by the audience id:

```shell
terraform import bivrotha_audience.example <id>
```
