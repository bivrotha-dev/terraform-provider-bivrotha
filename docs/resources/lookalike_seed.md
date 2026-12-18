---
page_title: "bivrotha_lookalike_seed Resource - bivrotha"
subcategory: ""
description: |-
  A lookalike seed: the people new visitors are compared with.
---

# bivrotha_lookalike_seed (Resource)

A lookalike seed: the people new visitors are compared with, from a segment, audience, uploaded list or
predicate (at least 50 members). Use it in audiences as `lookalike("<name>", 90)` and in journeys with the
`lookalike` condition. `best_customers` is built in and not managed here. Any change recreates the seed.

API: GET/POST/DELETE `/api/v1/lookalike/seeds`.

## Example Usage

```terraform
resource "bivrotha_lookalike_seed" "vips" {
  name   = "vips"
  source = "segment"
  ref    = bivrotha_audience.vips.id
}
```

## Import

```shell
terraform import bivrotha_lookalike_seed.vips '<seed_id>'
```

## Schema

### Arguments

- `name` (String, Required, forces replacement)
- `source` (String, Required, forces replacement) `segment`, `audience`, `list` or `predicate`.
- `ref` (String, Required, forces replacement) Segment, audience or list id, or the predicate.

### Read-Only

- `id` (String) Seed id.
