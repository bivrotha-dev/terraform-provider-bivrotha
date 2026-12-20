---
page_title: "bivrotha_catalog_category_map Resource - bivrotha"
subcategory: ""
description: |-
  One entry of the category map of the organisation's catalogs (RC-41): a category path as items spell it maps to up to 5 shared taxonomy nodes with weights. An item at or below the path takes them when it is written or re-mapped (POST /catalogs/remap). Destroy deletes the entry; stored items keep their taxonomy until they are re-mapped.
---

# bivrotha_catalog_category_map (Resource)

One entry of the category map of the organisation's catalogs (RC-41): a category path as items spell it maps to up to 5 shared taxonomy nodes with weights. An item at or below the path takes them when it is written or re-mapped (`POST /catalogs/remap`). Destroy deletes the entry; stored items keep their taxonomy until they are re-mapped.

API: GET/PUT `/api/v1/catalogs/category-map`.

## Example Usage

```terraform
resource "bivrotha_catalog_category_map" "pokemon" {
  category = "Trading Cards > Pokemon"
  nodes    = jsonencode({ "commerce.collectibles.trading_cards.collectible_card_games" = 1 })
}
```

## Schema

### Arguments

- `category` (String, Required, forces replacement) The category path, for example `Trading Cards > Pokemon`.
- `nodes` (String, Required) JSON object (use `jsonencode`): node id to weight in (0, 1], at most 5 nodes. A node must be in the shared taxonomy and not sensitive, or be your own `private/<key>/<value>`.

### Read-Only

- `id` (String) Resource id (the category).

## Import

```shell
terraform import bivrotha_catalog_category_map.this 'Trading Cards > Pokemon'
```
