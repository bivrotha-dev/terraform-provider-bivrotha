---
page_title: "bivrotha_group_benchmark Resource - bivrotha"
subcategory: ""
description: |-
  A benchmark between the groups of one kind (MK-15): once a day the engine stores each cohort's quartiles and each group's percentile. A cohort under min_groups has no quartiles and no percentile.
---

# bivrotha_group_benchmark (Resource)

A benchmark between the groups of one kind (MK-15): once a day the engine stores each cohort's quartiles and each group's percentile. A cohort under min_groups has no quartiles and no percentile.

API: GET/PUT/DELETE `/api/v1/profiles/groups/benchmarks`.

## Example Usage

```terraform
resource "bivrotha_group_benchmark" "sell_through" {
  name       = "sell_through"
  kind       = "store"
  metric     = "sell_through_90d"
  cohort_by  = ["platform"]
  min_groups = 20
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement)
- `kind` (String, Required)
- `metric` (String, Required) A group computed trait (unit group, group_kind equal to kind), or trait.<key> for a numeric group trait.
- `cohort_by` (List of String, Optional) Up to three group trait keys whose values make the cohorts; none = one cohort of every group of the kind.
- `min_groups` (Number, Optional) The floor, 5-10000. Default 20.
- `epsilon` (Number, Optional) Unset: exact quartiles. A positive number adds noise and shows each group only its quartile band.
- `higher_is_better` (Boolean, Optional) false: a lower value ranks higher. Default true.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_group_benchmark.this '<name>'
```
