---
page_title: "bivrotha_catalog_feed Resource - bivrotha"
subcategory: ""
description: |-
  A pull feed that fills a recommendation catalog (REC-3). Changing the url, format, mode, interval or column mapping updates the feed in place and keeps its hook token; changing the catalog replaces the feed.
---

# bivrotha_catalog_feed (Resource)

A pull feed that fills a recommendation catalog (REC-3). Changing the url, format, mode, interval or column mapping updates the feed in place and keeps its hook token; changing the catalog replaces the feed.

API: GET/POST/PATCH/DELETE `/api/v1/catalogs/feeds`.

## Example Usage

```terraform
resource "bivrotha_catalog_feed" "products" {
  catalog       = bivrotha_catalog.shop.name
  url           = "https://shop.example.com/feed.xml"
  format        = "product_xml"
  every_minutes = 60

  # item field -> source column; see /docs/reference/catalog-feed-columns
  field_map = jsonencode({
    "attributes.condition" = "g:condition"
    owner                  = "custom_label_0"
  })
}

# A delta feed: only what changed since the last successful run (mode upsert).
resource "bivrotha_catalog_feed" "delta" {
  catalog       = bivrotha_catalog.shop.name
  url           = "https://shop.example.com/delta.json?updated_since={lastRunAt}"
  format        = "json"
  mode          = "upsert"
  every_minutes = 5
}

# The change-hook token (X-Bivrotha-Feed-Token) for your shop platform's webhook.
output "feed_hook_token" {
  value     = bivrotha_catalog_feed.products.hook_token
  sensitive = true
}
```

## Schema

### Arguments

- `catalog` (String, Required, forces replacement) Catalog name. A feed cannot move to another catalog.
- `url` (String, Required) https URL of the feed. A delta feed (mode `upsert`) may carry `{lastRunAt}` or `{lastRunAtUnix}` in the path or query.
- `format` (String, Required) json, csv or product_xml.
- `mode` (String, Optional) replace or upsert. Default `replace`.
- `every_minutes` (Number, Optional) Pull interval, 5-10080. Default 60.
- `field_map` (String, Optional) Column mapping as JSON (use `jsonencode`): item field or `attributes.<name>` to the feed's source column.

### Read-Only

- `id` (String) Resource id. It stays the same when a setting changes.
- `hook_token` (String, Sensitive) Change-hook token, set when the feed is created and kept on every update. Changing a setting never issues a new one. To rotate it, call `POST /api/v1/catalogs/feeds/rotate-token?id=<id>` (the old token stops working at once).

## Import

```shell
terraform import bivrotha_catalog_feed.this '<feedId>'
```

An imported feed has no `hook_token` in state (the API shows it once, when it is created).
