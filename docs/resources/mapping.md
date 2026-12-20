---
page_title: "bivrotha_mapping Resource - bivrotha"
subcategory: ""
description: |-
  A rule that maps a value of an event field to a taxonomy node.
---

# bivrotha_mapping (Resource)

A rule that maps a value of an event field to a taxonomy node, so events become interests. `match` limits
the rule to some values: exactly one of `equals`, `oneOf` (up to 200 values), `prefix` or `contains`,
compared without case, spacing or punctuation. Without `match` the rule applies to every value. Rules are
tried in the order equals, oneOf, prefix, contains, any, and the first match wins. A rule with the same
match as another rule of the field replaces it.

The management API removes the mappings of a field together (DELETE `/api/v1/mappings`). Destroy removes them when this rule is the field's only one. When other rules of the field remain, destroy forgets the rule in state, leaves it in effect and warns; destroy the other rules too (the last one removes the field's mappings).

API: PUT/DELETE `/api/v1/mappings`, read via GET `/api/v1/mappings?event=`.

Import with `<event>|<source path>|<match as JSON>`, e.g.
`terraform import bivrotha_mapping.sneakers 'listing_viewed|/category|{"oneOf":["boots","clogs","sneakers"]}'`.

## Example Usage

```terraform
resource "bivrotha_mapping" "sneakers" {
  event_name       = "listing_viewed"
  source_path      = "/category"
  taxonomy_node_id = "commerce.fashion.footwear"
  match            = jsonencode({ oneOf = ["sneakers", "boots", "clogs"] })
}

resource "bivrotha_mapping" "any_trading_card" {
  event_name       = "listing_viewed"
  source_path      = "/category"
  taxonomy_node_id = "commerce.collectibles.trading_cards"
  match            = jsonencode({ prefix = "trading card" })
}
```

## Schema

- `event_name` (String, Required) The event the field belongs to. Changing it recreates the resource.
- `source_path` (String, Required) JSON pointer of the field, e.g. `/category`. Changing it recreates the resource.
- `taxonomy_node_id` (String, Required) The taxonomy node the matching values mean.
- `match` (String, JSON) Use `jsonencode`: exactly one of `equals`, `oneOf` (a list, up to 200), `prefix` or `contains`. Unset = every value. Changing it recreates the resource.
- `weight` (Number) Weight of the rule, 0 to 1. Default 1.
- `id` (String, Read-only) `<event>|<source path>|<match>`.
