---
page_title: "bivrotha_catalogs Data Source - bivrotha"
subcategory: ""
description: |-
  All recommendation catalogs.
---

# bivrotha_catalogs (Data Source)

All recommendation catalogs. API: GET `/api/v1/catalogs`.

## Example Usage

```terraform
data "bivrotha_catalogs" "all" {}

output "catalogs_count" {
  value = data.bivrotha_catalogs.all.total
}
```

## Schema

### Read-Only

- `items` (String) The rows as a JSON list (use `jsondecode`).
- `total` (Number) Number of rows.
