---
page_title: "bivrotha_sources Data Source - bivrotha"
subcategory: ""
description: |-
  All sources.
---

# bivrotha_sources (Data Source)

All sources. API: GET `/api/v1/sources`.

## Example Usage

```terraform
data "bivrotha_sources" "all" {}

output "sources_count" {
  value = data.bivrotha_sources.all.total
}
```

## Schema

### Read-Only

- `items` (String) The rows as a JSON list (use `jsondecode`).
- `total` (Number) Number of rows.
