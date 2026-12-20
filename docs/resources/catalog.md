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
  # the categories that complete a look (RC-63), best first
  complements = {
    "Tops" = ["Bottoms", "Shoes"]
  }
}

# one item per seller of the shop, kept current by the catalog job (RC-113)
resource "bivrotha_catalog" "sellers" {
  name         = "sellers"
  derived_from = bivrotha_catalog.shop.name
  group_by     = "owner"
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement)
- `description` (String, Optional)
- `vector` (String, Optional) Item vector space as JSON (use jsonencode): `{name, dimensions (8-1024), metric (cosine, dot or l2)}`. Changing it while items hold vectors is refused (409); clear them first with DELETE `/catalogs/vectors`.
- `vectors` (String (JSON), Optional) Up to 4 named vector spaces as JSON (use jsonencode): `{name = {dim = 8-1024, source = "client" | "computed" | "endpoint", metric, url, secretRef, input}}`. A client space takes the vectors items send as `vectors.<name>`, a computed space is filled by Bivrotha from the item's words, an endpoint space is fetched from your https embedding endpoint. Not together with `vector`. Changing or removing a space that holds vectors is refused (409 `vector_space_locked`); empty it first with PUT `/catalogs?resetVectors=<name>`.
- `sell_score` (String (JSON), Optional) Sell-through score (MK-38): {enabled, horizonDays} with horizonDays 7-90 (default 30). Off by default; the model trains weekly once the catalog has 500 listed items with sales. Leave it out to keep the current setting.
- `sold_retention_days` (Number, Optional) Days a sold or ended item stays as a tombstone (readable, usable as an anchor, never recommended) before the catalog job deletes it, 1-365. Default 90.
- `stock_from_events` (Boolean, Optional) When true, a server-authenticated purchase, order_completed or inventory_sold event lowers the stock of the items it names and an item at stock 0 becomes sold. Default false. Restock with PATCH `/catalogs/items`.
- `sold_on_purchase` (Boolean, Optional) MK-73: when true, a live event named in `sold_events`, sent with server credentials and effects all (never a browser's, an import's, a test or a duplicate), lowers the stock of the items it names when it is accepted; an item at stock 0 (none set counts as one unit) becomes sold and leaves every recommend answer from the next call. Default false.
- `sold_events` (List of String, Optional) MK-73: the event names that count as a sale for `sold_on_purchase` (1-20). Unset = `purchase`.
- `retain_unavailable_days` (Number, Optional) MK-73: days a row a replace, replace feed run or warehouse delete would delete stays as an unavailable item (never recommended, still an anchor of similar) before the catalog job deletes it, 0-365; 0 deletes at once. Default 90.
- `external_signal_weight` (Number, Optional) MK-76: how much views and saves reported by another system (PUT /catalogs/items/signals) count in popular and trending, 0-5; 0 leaves ranking as if none were reported. Default 0.25.
- `external_save_weight` (Number, Optional) MK-76: how many views one reported save is worth in popular, 0-100. Default 3.
- `pair_level` (String, Optional) Which level viewed_together, bought_together, for_you, popular_in_segment and lookalike count at (MK-39): `auto` (what people did with the item and, where it has none, with the items of its product group: the `productKey` of the catalog item, else the same brand and category), `item` (the item only) or `group` (the product group first). Default `auto`.
- `group_fallback` (String, Optional) The key an item without a `productKey` takes in this catalog (MK-39), as JSON (use `jsonencode`): `{fields, priceBands}`. `fields` are 1-6 of `brand`, `category`, `owner`, `attributes.<key>`; `priceBands` are ascending upper bounds (up to 20) that add the price band to the key, or null for none. An item whose fields are all empty has no fallback key. Unset: the brand, the top of the category path and the best taxonomy node. Changing it recomputes the keys of the catalog's items.
- `derived_from` (String, Optional) The name of a catalog this one is derived from (RC-113): its items are one per group of the source's items (set `group_by` too), rebuilt by the catalog job within 15 minutes of a change, and the recommend strategies work on them (sellers to follow, brands to explore). The source must exist and not be derived itself. Changing it empties the catalog and rebuilds it; removing it makes the catalog ordinary again and keeps its items. A derived catalog refuses feeds, imports and replace (409 `derived_catalog`).
- `group_by` (String, Optional) The field of the source's items whose value is a group, one derived item each: `owner`, `brand`, `category` or `attributes.<key>`. Set together with `derived_from`.
- `complements` (Map of List of String, Optional) The categories that complete a look (RC-63), as the manual map of `PUT /catalogs/complements`: a category path prefix to the 1-20 category path prefixes that go with it, best first (up to 500 keys, strings up to 512 characters). Matched without regard to case on whole ` > ` segments; the longest key wins. The recommend strategy `complements` ranks the items of those categories for an anchor item. Replaces the whole manual map of the catalog; leave it out to keep the stored one. Pairs learned from purchases are not part of it.
- `replace_max_delete_share` (Number, Optional) The share (0-1) of a catalog of 20 items or more that a replace (session commit, single-request replace or feed run) may delete without force; a bigger one is refused with 409 `replace_would_delete_too_much`. Default 0.5.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_catalog.this '<name>'
```
