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
- `rules` (String, Optional) JSON: pin, boost, bury, diversity, affinity, statedPreference, networkInterests. A boost or bury entry takes one matcher: `value`, `values` (any of up to 100), `range` (gte, gt, lte, lt) or `decay` (a half-life such as 14d on createdAt, updatedAt or restockedAt); `op` eq (default), lt or gt compares sell_score, price or stock. `affinity` (price, condition; 0 to 1) lifts the price band and condition the person tends to pick, `statedPreference` (weight 0 to 5, perField) the stated brand and size, and `networkInterests = false` keeps the network out of the ranking, e.g. `jsonencode({boost = [{field = "priceVsReference", range = {lte = 0.8}, weight = 0.5}], networkInterests = false})`.
- `limit` (Number, Optional) Default 10.
- `timeout_ms` (Number, Optional) Default deadline in milliseconds, 20-5000, for calls to this slot; a request's own `timeoutMs` wins. Unset = none.
- `flag_key` (String, Optional) Flag whose variants configure the slot (see `variants`).
- `variant_strategies` (String, Optional) Deprecated: use `variants`. JSON: variant -> strategy. The server reads it as `variants.<key>.strategy` and still returns it for every variant that has a strategy of its own.
- `variants` (String, Optional) JSON, per flag variant: what that arm changes in the slot, for example `{treatment = {strategy = "similar", limit = 4, rules = {boost = []}}, holdout = {strategy = "none"}}`. Fields are strategy, filters, rules, preferences, weights and limit; filters and rules replace key by key. Strategy `none` shows nothing (a holdout).
- `fallbacks` (List of String, Optional) Non-personal strategies tried in order when the slot's strategy finds nothing: `trending`, `popular`, `newest`, `popular_in_segment`, `back_in_stock`, `price_dropped` (at most 5). An empty list tries none. Unset: trending, popular, newest. A request's own `fallbacks` win.
- `min_items` (Number, Optional) At most `limit`. Fewer items than this answers no items with fallback `below_min`. Unset: 0. A request's own `minItems` wins.
- `top_up` (Boolean, Optional) `true` fills a list shorter than `limit` from the fallbacks; each added item is marked `fallback`. Unset: false. A request's own `topUp` wins.
- `attribution` (String, Optional) JSON: `clickWindowDays` 1-30 (default 7) and `viewWindowDays` 0-30 (default 1; 0 turns view-through off): how long after a click or a view a purchase still counts for the slot.
- `goals` (String, Optional) JSON list of at most 10 `{event, match}`: events that count as a conversion of the slot besides a purchase, each reported as its own rate. `match` is `item` or `owner`; write it out, the API answers it with its default `item`.
- `primary_goal` (String, Optional) Default `click`. The goal the report's lift is computed on: `click`, `purchase` or the `event` of one of the goals.
- `paging` (Boolean, Optional) `true` stores the ranked list of every first call (up to 1000 items) so `nextCursor` pages through it. Unset: false. A request's own `paging` wins.
- `mix` (String, Optional) JSON (use `jsonencode`): a list of 2 to 5 `{strategy, share, itemId, itemIds, segmentId}` blended into one list by share, used instead of `strategy`. A flag variant that maps to a strategy replaces it. A request's own `strategy` or `mix` wins.
- `links` (String, Optional) Default of a recommend request's `links` as JSON (use `jsonencode`): `true`, or `{onUnavailable = "similar" or "original", fallbackUrl = "https://...", ttlDays = 1-90, image = true}`. Every item then gets a `clickUrl` (and `imageUrl`) that records the click and goes to the item, or to a similar one when it has sold; server callers only. Unset: none. A request's own `links` win.
- `exposure` (String, Optional) The slot's exposure rule (RC-55) as JSON (use jsonencode): `{field = "owner", maxShare = 0.2, minSample = 1000, explore = {share = 0.1, belowShown = 500, windowDays = 7}}`. field is owner or brand; impressions are counted from recommendation_shown events. A value at or above maxShare (0 to 1) of today's impressions, once the slot has minSample of them (default 1000), moves behind the others, never removed. explore reserves round(share x limit) positions (at least 1 from limit 5), spread from position 3, for the newest items whose value was shown fewer than belowShown times in the last windowDays days (1-90, default 7); they are marked exploration. Unset: no rule.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_recommendation_slot.this '<name>'
```
