---
page_title: "bivrotha_catalog_owners Data Source - bivrotha"
subcategory: ""
description: |-
  The owner (seller) records of a catalog.
---

# bivrotha_catalog_owners (Data Source)

The owner (seller) records of a catalog: id, status (`active`, `paused`, `suspended`), rating and attributes. Owners are data written by the backend (`PUT /v1/catalog/owners`), so this is a data source and not a resource. API: GET `/api/v1/catalogs/owners`.

## Example Usage

```terraform
data "bivrotha_catalog_owners" "held" {
  catalog = "default"
  status  = "suspended"
}

output "held_owners" {
  value = data.bivrotha_catalog_owners.held.total
}
```

## Schema

### Arguments

- `catalog` (String, Optional) The catalog name. Default `default`.
- `status` (String, Optional) Only owners in this status.

### Read-Only

- `items` (String) The rows as a JSON list (use `jsondecode`).
- `total` (Number) Number of rows.
