---
page_title: "bivrotha_recommendation_slot Resource - bivrotha"
subcategory: ""
description: |-
  A named recommendation slot (REC-4): catalog, strategy, filters, rules and an optional experiment flag.
---

# bivrotha_recommendation_slot (Resource)

A named recommendation slot (REC-4): catalog, strategy, filters, rules and an optional experiment flag.

API: GET/PUT/DELETE `/api/v1/catalogs/slots`.

## Example Usage

```terraform
resource "bivrotha_recommendation_slot" "home" {
  name     = "home"
  catalog  = bivrotha_catalog.shop.name
  strategy = "for_you"
  limit    = 12
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement)
- `catalog` (String, Required)
- `strategy` (String, Optional) Default `for_you`.
- `filters` (String, Optional) JSON.
- `rules` (String, Optional) JSON: pin, boost, bury, diversity. A boost or bury entry may carry `op` eq (default), lt or gt; lt and gt compare numerically on sell_score, price or stock.
- `limit` (Number, Optional) Default 10.
- `flag_key` (String, Optional)
- `variant_strategies` (String, Optional) JSON: variant -> strategy.
- `fallbacks` (List of String, Optional) Non-personal strategies tried in order when the slot's strategy finds nothing: `trending`, `popular`, `newest`, `popular_in_segment`, `back_in_stock`, `price_dropped` (at most 5). An empty list tries none. Unset: trending, popular, newest. A request's own `fallbacks` win.
- `min_items` (Number, Optional) At most `limit`. Fewer items than this answers no items with fallback `below_min`. Unset: 0. A request's own `minItems` wins.
- `top_up` (Boolean, Optional) `true` fills a list shorter than `limit` from the fallbacks; each added item is marked `fallback`. Unset: false. A request's own `topUp` wins.
- `paging` (Boolean, Optional) `true` stores the ranked list of every first call (up to 1000 items) so `nextCursor` pages through it. Unset: false. A request's own `paging` wins.
- `mix` (String, Optional) JSON (use `jsonencode`): a list of 2 to 5 `{strategy, share, itemId, itemIds, segmentId}` blended into one list by share, used instead of `strategy`. A flag variant that maps to a strategy replaces it. A request's own `strategy` or `mix` wins.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_recommendation_slot.this '<name>'
```
