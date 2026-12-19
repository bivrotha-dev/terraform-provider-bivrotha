---
page_title: "bivrotha_custom_aspect Resource - bivrotha"
subcategory: ""
description: |-
  An aspect this org defines for itself, in the namespace x.<name>.
---

# bivrotha_custom_aspect (Resource)

An aspect this org defines for itself, named `x.<name>`. It gets what a standard aspect gets: a type
check, purposes, consent, decay by half-life, explain, audiences and a slot in the lookalike vector.
It stays inside the org: it never carries a network or licensing purpose, and a special-category
aspect needs a `category` and always requires explicit consent. Each apply replaces the whole aspect;
the type cannot change (changing `type` or `key` recreates the aspect). Destroy stops the mapping;
values already stored stay on profiles as plain traits.

API: PUT/GET/DELETE `/api/v1/aspects/custom/{key}`.

Import with the aspect key, e.g. `terraform import bivrotha_custom_aspect.marketplaces_connected x.marketplaces_connected`.

## Example Usage

```terraform
resource "bivrotha_custom_aspect" "marketplaces_connected" {
  key            = "x.marketplaces_connected"
  label          = "Marketplaces connected"
  type           = "integer"
  half_life_days = 30
  relations = jsonencode([
    { type = "correlates_with", to = "marketplace_seller.other_sales_channels", weight = 0.6 }
  ])
}

resource "bivrotha_custom_aspect" "seller_tier" {
  key         = "x.seller_tier"
  label       = "Seller tier"
  description = "Which tier of the org's own programme the seller is on."
  type        = "enum"
  values      = ["starter", "growth", "scale"]
  purposes    = ["analytics", "personalization_site"]
}
```

## Schema

- `key` (String, Required) Aspect key, `x.<name>` (`a-z`, `0-9`, `_`; the name is 64 characters at most). Changing it recreates the aspect.
- `label` (String, Required) Label shown in the dashboard.
- `type` (String, Required) Value type: `string`, `integer`, `number`, `boolean`, `date`, `datetime`, `enum`, `multi_enum`, `money`, `ratio`, `score`, `range`, `array`, `map`, `object`, `id` or `entity_list`. Changing it recreates the aspect.
- `description` (String) What the value is.
- `values` (List of String) Members of an `enum` or `multi_enum` aspect (`a-z`, `0-9`, `_`).
- `unit` (String) Unit of a numeric value, for display.
- `cardinality` (String) `one` or `many`.
- `pii` (String) `none`, `indirect` or `direct`.
- `sensitivity` (String) `standard`, `personal`, `sensitive` or `special`.
- `category` (String) The special category; required with sensitivity `special`.
- `explicit_consent` (Boolean) Require explicit consent.
- `sources` (List of String) `declared`, `observed`, `inferred`, `derived`, `third_party`, `system` or `measured`. Default `observed`.
- `half_life_days` (Number) Days for the value's confidence to halve, 1 to 3650. Unset = no decay.
- `purposes` (List of String) Purposes the value may be used for. Never `personalization_network`, `network_contribution`, `network_linking` or `data_licensing`. Default by sensitivity.
- `relations` (String, JSON) Use `jsonencode`: a list of `{type, to, weight}`. `to` is a standard key or another `x.<name>` of the org; `correlates_with`, `influences` and `predicts` need a `weight` in [-1, 1].
- `inferable` (Boolean) `false` keeps the value out of interest inference. Unset = true.
- `etag` (String, Read-only) ETag of the aspect when last read; sent as `If-Match` on change and destroy.
- `updated_at` (String, Read-only) When the aspect last changed.
- `id` (String, Read-only) The aspect key.
