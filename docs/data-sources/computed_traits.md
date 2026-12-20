---
page_title: "bivrotha_computed_traits Data Source - bivrotha"
subcategory: ""
description: |-
  All computed traits, each with its build state: `status` (pending, backfilling or ready), `backfill` and `coverage`.
---

# bivrotha_computed_traits (Data Source)

All computed traits, each with its build state: `status` (`pending`, `backfilling` or `ready`), `backfill` (processed, total, startedAt, finishedAt, scope) and `coverage` (profiles, withValue, at). API: GET `/api/v1/computed-traits`.

## Example Usage

```terraform
data "bivrotha_computed_traits" "all" {}

output "computed_traits_count" {
  value = data.bivrotha_computed_traits.all.total
}

# names of the traits still being built
output "computed_traits_building" {
  value = [for t in jsondecode(data.bivrotha_computed_traits.all.items) : t.name if t.status != "ready"]
}
```

## Schema

### Read-Only

- `items` (String) The rows as a JSON list (use `jsondecode`).
- `total` (Number) Number of rows.
