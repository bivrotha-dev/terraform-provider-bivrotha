---
page_title: "bivrotha_catalog Resource - bivrotha"
subcategory: ""
description: |-
  A named recommendation catalog (REC-4). Destroy deletes it with its items and feeds.
---

# bivrotha_catalog (Resource)

A named recommendation catalog (REC-4). Destroy deletes it with its items and feeds.

API: GET/PUT/DELETE `/api/v1/catalogs`.

## Example Usage

```terraform
resource "bivrotha_catalog" "shop" {
  name        = "shop"
  description = "Products for recommendations"
  sell_score  = jsonencode({ enabled = true, horizonDays = 30 })
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement)
- `description` (String, Optional)
- `sell_score` (String (JSON), Optional) Sell-through score (MK-38): {enabled, horizonDays} with horizonDays 7-90 (default 30). Off by default; the model trains weekly once the catalog has 500 listed items with sales. Leave it out to keep the current setting.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_catalog.this '<name>'
```
