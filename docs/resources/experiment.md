---
page_title: "bivrotha_experiment Resource - bivrotha"
subcategory: ""
description: |-
  An experiment on a flag (FLG-2). Design fields change in place only while the experiment is a draft; start and stop it with the API or dashboard.
---

# bivrotha_experiment (Resource)

An experiment on a flag (FLG-2). Design fields change in place only while the experiment is a draft; start and stop it with the API or dashboard.

API: POST `/api/v1/experiments`, GET/PATCH/DELETE `/api/v1/experiments/{id}`.

## Example Usage

```terraform
resource "bivrotha_experiment" "checkout" {
  property_id    = bivrotha_property.shop.id
  flag_key       = bivrotha_flag.checkout.key
  name           = "One-page checkout"
  primary_metric = "purchase"
  hypothesis     = "A shorter checkout converts more visitors."
  guardrails     = jsonencode([{ event = "refund", max_drop_pct = 5 }])
}
```

## Schema

### Arguments

- `property_id` (String, Required, forces replacement)
- `flag_key` (String, Required, forces replacement)
- `name` (String, Required)
- `primary_metric` (String, Required)
- `hypothesis` (String, Optional)
- `guardrails` (String (JSON), Optional)
- `control_variant` (String, Optional)
- `baseline_rate` (Number, Optional, default 0.1)
- `min_detectable_effect` (Number, Optional, default 0.1)
- `alpha` (Number, Optional, default 0.05)
- `power` (Number, Optional, default 0.8)
- `auto_rollback` (Bool, Optional, default true)

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_experiment.this '<experiment_id>'
```
