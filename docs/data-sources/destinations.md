---
page_title: "bivrotha_destinations Data Source - bivrotha"
subcategory: ""
description: |-
  All destinations.
---

# bivrotha_destinations (Data Source)

All destinations. API: GET `/api/v1/destinations`.

## Example Usage

```terraform
data "bivrotha_destinations" "all" {}

output "destinations_count" {
  value = data.bivrotha_destinations.all.count
}
```

## Schema

### Read-Only

- `items` (String) The rows as a JSON list (use `jsondecode`).
- `count` (Number) Number of rows.
