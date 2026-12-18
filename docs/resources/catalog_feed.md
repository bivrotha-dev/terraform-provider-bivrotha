---
page_title: "bivrotha_catalog_feed Resource - bivrotha"
subcategory: ""
description: |-
  A pull feed that fills a recommendation catalog (REC-3). Any change replaces the feed (new hook token).
---

# bivrotha_catalog_feed (Resource)

A pull feed that fills a recommendation catalog (REC-3). Any change replaces the feed (new hook token).

API: GET/POST/DELETE `/api/v1/catalogs/feeds`.

## Example Usage

```terraform
resource "bivrotha_catalog_feed" "products" {
  catalog       = bivrotha_catalog.shop.name
  url           = "https://shop.example.com/feed.xml"
  format        = "product_xml"
  every_minutes = 60
}
```

## Schema

### Arguments

- `catalog` (String, Required, forces replacement)
- `url` (String, Required, forces replacement)
- `format` (String, Required, forces replacement) json, csv or product_xml.
- `mode` (String, Optional, forces replacement) replace or upsert.
- `every_minutes` (Number, Optional, forces replacement) Default 60.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_catalog_feed.this '<feedId>'
```
