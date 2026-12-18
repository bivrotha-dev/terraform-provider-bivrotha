---
page_title: "bivrotha_computed_trait Resource - bivrotha"
subcategory: ""
description: |-
  A computed trait (PRO-11): a counter or aggregate over events, returned on the profile.
---

# bivrotha_computed_trait (Resource)

A computed trait (PRO-11): a counter or aggregate over events, returned on the profile.

API: GET/PUT/DELETE `/api/v1/computed-traits`.

## Example Usage

```terraform
resource "bivrotha_computed_trait" "orders_30d" {
  name        = "orders_30d"
  event       = "purchase"
  agg         = "count"
  window_days = 30
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement)
- `event` (String, Required)
- `agg` (String, Required)
- `window_days` (Number, Required)
- `field` (String, Optional) Event field aggregated.
- `where` (String, Optional) JSON list of {path, op, value}.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_computed_trait.this '<name>'
```
