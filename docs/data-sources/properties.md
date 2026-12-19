---
page_title: "bivrotha_properties Data Source - bivrotha"
subcategory: ""
description: |-
  All properties of the org.
---

# bivrotha_properties (Data Source)

All properties of the org. API: GET `/api/v1/properties`.

## Example Usage

```terraform
data "bivrotha_properties" "all" {}

output "properties_count" {
  value = data.bivrotha_properties.all.total
}
```

## Schema

### Read-Only

- `items` (String) The rows as a JSON list (use `jsondecode`).
- `total` (Number) Number of rows.
