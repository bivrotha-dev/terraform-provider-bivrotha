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
  guardrails = jsonencode([
    { event = "refund", max_drop_pct = 5 },
    { metric = { event = "refund_requested", kind = "count" }, direction = "rise", max_change_pct = 10 },
  ])
  secondary_metrics = jsonencode([{ event = "page_view", kind = "count" }])
  analysis          = "sequential"
}
```

## Schema

### Arguments

- `property_id` (String, Required, forces replacement)
- `flag_key` (String, Required, forces replacement)
- `name` (String, Required)
- `primary_metric` (String, Required)
- `hypothesis` (String, Optional)
- `primary_metric_spec` (String (JSON), Optional) The primary metric as an object (`event`, `kind`, `where`, `valueAttr`, `windowSecs`, `retention`, `after`). Takes the place of `primary_metric`'s event-only form.
- `secondary_metrics` (String (JSON), Optional) A list of metric objects read out next to the primary; not corrected for multiple comparisons.
- `guardrails` (String (JSON), Optional) A list of guardrails: `{event, max_drop_pct}`, or `{metric, direction, max_change_pct, min_exposed}` for any metric and a drop or a rise.
- `control_variant` (String, Optional)
- `baseline_rate` (Number, Optional, default 0.1)
- `min_detectable_effect` (Number, Optional, default 0.1)
- `alpha` (Number, Optional, default 0.05)
- `power` (Number, Optional, default 0.8)
- `baseline_mean` (Number, Optional) Count and sum primary metric: per-person mean in the control, for the sample size.
- `baseline_sd` (Number, Optional) Count and sum primary metric: per-person standard deviation in the control.
- `analysis` (String, Optional, default `sequential`) `sequential` (always-valid p-value, safe to peek) or `fixed` (p-value withheld until the planned sample).
- `auto_rollback` (Bool, Optional, default true)

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_experiment.this '<experiment_id>'
```
