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

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_prediction.this '<name>'
```
