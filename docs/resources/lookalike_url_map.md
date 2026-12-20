---
page_title: "bivrotha_lookalike_url_map Resource - bivrotha"
subcategory: ""
description: |-
  The org's URL map for lookalike landing pages (one per org).
---

# bivrotha_lookalike_url_map (Resource)

The org's URL map for lookalike landing pages (one per org): rules that turn a landing URL into a
category, an item or an owner, the first match winning. Destroy removes the map.

API: GET/PUT `/api/v1/lookalike/url-map`.

Import with the fixed id `lookalike_url_map`.

## Example Usage

```terraform
resource "bivrotha_lookalike_url_map" "this" {
  rules = jsonencode([
    { pattern = "/c/{category}/*" },
    { pattern = "/listing/{itemId}" },
    { pattern = "/seller/{owner}" },
    { pattern = "/sale/*", category = "lifestyle.fashion" },
  ])
}
```

## Schema

- `rules` (String) JSON list of at most 200 rules, e.g. `jsonencode([{pattern = "/c/{category}/*"}, {pattern = "/listing/{itemId}"}, {pattern = "/sale/*", category = "lifestyle"}])`. A pattern is a path of literal segments, the captures `{category}`, `{itemId}` and `{owner}` (once each) and a final `*` for the rest; give a fixed `category` instead of `{category}`. No host, no query.
