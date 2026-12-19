---
page_title: "bivrotha_audiences Data Source - bivrotha"
subcategory: ""
description: |-
  All audiences.
---

# bivrotha_audiences (Data Source)

All audiences. API: GET `/api/v1/audiences`.

## Example Usage

```terraform
data "bivrotha_audiences" "all" {}

output "audiences_count" {
  value = data.bivrotha_audiences.all.total
}
```

## Schema

### Read-Only

- `items` (String) The rows as a JSON list (use `jsondecode`).
- `total` (Number) Number of rows.
