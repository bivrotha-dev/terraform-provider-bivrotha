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
  # your own item embeddings (MK-40): send them as `vector` on catalog items
  vector = jsonencode({ name = "embedding", dimensions = 512, metric = "cosine" })
  sell_score  = jsonencode({ enabled = true, horizonDays = 30 })
  # sold items stay readable for 30 days; a server purchase event lowers stock
  sold_retention_days = 30
  stock_from_events   = true
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement)
- `description` (String, Optional)
- `vector` (String, Optional) Item vector space as JSON (use jsonencode): `{name, dimensions (8-1024), metric (cosine, dot or l2)}`. Changing it while items hold vectors is refused (409); clear them first with DELETE `/catalogs/vectors`.
- `vectors` (String (JSON), Optional) Up to 4 named vector spaces as JSON (use jsonencode): `{name = {dim = 8-1024, source = "client" | "computed" | "endpoint", metric, url, secret_ref, input}}`. A client space takes the vectors items send as `vectors.<name>`, a computed space is filled by Bivrotha from the item's words, an endpoint space is fetched from your https embedding endpoint. Not together with `vector`. Changing or removing a space that holds vectors is refused (409 `vector_space_locked`); empty it first with PUT `/catalogs?resetVectors=<name>`.
- `sell_score` (String (JSON), Optional) Sell-through score (MK-38): {enabled, horizonDays} with horizonDays 7-90 (default 30). Off by default; the model trains weekly once the catalog has 500 listed items with sales. Leave it out to keep the current setting.
- `sold_retention_days` (Number, Optional) Days a sold or ended item stays as a tombstone (readable, usable as an anchor, never recommended) before the catalog job deletes it, 1-365. Default 90.
- `stock_from_events` (Boolean, Optional) When true, a server-authenticated purchase, order_completed or inventory_sold event lowers the stock of the items it names and an item at stock 0 becomes sold. Default false. Restock with PATCH `/catalogs/items`.
- `pair_level` (String, Optional) Which level viewed_together, bought_together, for_you, popular_in_segment and lookalike count at (MK-39): `auto` (what people did with the item and, where it has none, with the items of its product group: the `groupId` of the catalog item, else the same brand and category), `item` (the item only) or `group` (the product group first). Default `auto`.
- `replace_max_delete_share` (Number, Optional) The share (0-1) of a catalog of 20 items or more that a replace (session commit, single-request replace or feed run) may delete without force; a bigger one is refused with 409 `replace_would_delete_too_much`. Default 0.5.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_catalog.this '<name>'
```
