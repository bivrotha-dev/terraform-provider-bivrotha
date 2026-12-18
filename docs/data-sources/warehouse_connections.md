---
page_title: "bivrotha_warehouse_connections Data Source - bivrotha"
subcategory: ""
description: |-
  All warehouse connections (no secrets).
---

# bivrotha_warehouse_connections (Data Source)

All warehouse connections (no secrets). API: GET `/api/v1/warehouse/connections`.

## Example Usage

```terraform
data "bivrotha_warehouse_connections" "all" {}

output "warehouse_connections_count" {
  value = data.bivrotha_warehouse_connections.all.count
}
```

## Schema

### Read-Only

- `items` (String) The rows as a JSON list (use `jsondecode`).
- `count` (Number) Number of rows.
