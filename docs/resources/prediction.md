---
page_title: "bivrotha_prediction Resource - bivrotha"
subcategory: ""
description: |-
  A prediction model spec. An edit clears trained weights so the next run retrains. Destroy retires the model.
---

# bivrotha_prediction (Resource)

A prediction model spec. An edit clears trained weights so the next run retrains. Destroy retires the model.

API: GET/POST/DELETE `/api/v1/predictions`.

## Example Usage

```terraform
resource "bivrotha_prediction" "churn" {
  name     = "churn"
  features = ["visits_30d", "orders_90d"]
  purpose  = "PURPOSE_ANALYTICS"
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement)
- `features` (List of String, Required)
- `purpose` (String, Required) `PURPOSE_*`.
- `l2` (Number, Optional) Defaults to 0.01.
- `learning_rate` (Number, Optional) Defaults to 0.5.
- `epochs` (Number, Optional) Defaults to 200.
- `holdout_pct` (Number, Optional) Defaults to 20.
- `min_examples` (Number, Optional) Defaults to 100.
- `label` (String, Optional) What the model predicts as JSON (use `jsonencode`): `{any_of = [{event, where = [{path, op, value}]}], absent}`. Positive when the person does any listed event (with its conditions) within the horizon, or none of them with `absent`.
- `population_audience_id` (String, Optional) Id of the audience the model trains and scores on (training uses who was in it at the cut-off). Leave it out for everyone with events.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_prediction.this '<name>'
```
