---
page_title: "bivrotha_computed_traits Data Source - bivrotha"
subcategory: ""
description: |-
  All computed traits.
---

# bivrotha_computed_traits (Data Source)

All computed traits. API: GET `/api/v1/computed-traits`.

## Example Usage

```terraform
data "bivrotha_computed_traits" "all" {}

output "computed_traits_count" {
  value = data.bivrotha_computed_traits.all.count
}
```

## Schema

### Read-Only

- `items` (String) The rows as a JSON list (use `jsondecode`).
- `count` (Number) Number of rows.
