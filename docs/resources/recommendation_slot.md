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
- `timeout_ms` (Number, Optional) Default deadline in milliseconds, 20-5000, for calls to this slot; a request's own `timeoutMs` wins. Unset = none.
- `flag_key` (String, Optional)
- `variant_strategies` (String, Optional) JSON: variant -> strategy.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_recommendation_slot.this '<name>'
```
