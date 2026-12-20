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
- `flag_key` (String, Optional) Flag whose variants configure the slot (see `variants`).
- `variants` (String, Optional) JSON, per flag variant: what that arm changes in the slot, for example `{treatment = {strategy = "similar", limit = 4, rules = {boost = []}}, holdout = {strategy = "none"}}`. Fields are strategy, filters, rules, preferences, weights and limit; filters and rules replace key by key. Strategy `none` shows nothing (a holdout).
- `variant_strategies` (String, Optional) Deprecated: use `variants`. JSON: variant -> strategy. The server reads it as `variants.<key>.strategy` and still returns it for every variant that has a strategy of its own.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_recommendation_slot.this '<name>'
```
