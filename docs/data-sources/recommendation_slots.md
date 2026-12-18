---
page_title: "bivrotha_recommendation_slots Data Source - bivrotha"
subcategory: ""
description: |-
  All recommendation slots.
---

# bivrotha_recommendation_slots (Data Source)

All recommendation slots. API: GET `/api/v1/catalogs/slots`.

## Example Usage

```terraform
data "bivrotha_recommendation_slots" "all" {}

output "recommendation_slots_count" {
  value = data.bivrotha_recommendation_slots.all.count
}
```

## Schema

### Read-Only

- `items` (String) The rows as a JSON list (use `jsondecode`).
- `count` (Number) Number of rows.
