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

An item experiment (the arm is a catalog item, not a person; see the flags guide):

```terraform
resource "bivrotha_experiment" "titles" {
  property_id    = bivrotha_property.shop.id
  flag_key       = bivrotha_flag.title_style.key
  name           = "Short titles"
  unit           = "item"
  primary_metric = "favorite_rate"
  metrics        = jsonencode(["views_per_day"])
  item_scope     = jsonencode({ catalog = "shop" })
  auto_rollback  = false
}
```

## Schema

### Arguments

- `property_id` (String, Required, forces replacement)
- `flag_key` (String, Required, forces replacement)
- `name` (String, Required)
- `primary_metric` (String, Required) Event name (conversion = did it after first exposure); for unit item also a ready-made metric name (favorite_rate, view_to_offer_rate, views_per_day, offers_per_day, sale).
- `hypothesis` (String, Optional)
- `primary_metric_spec` (String (JSON), Optional) The primary metric as an object (`event`, `kind`, `where`, `valueAttr`, `windowSecs`, `retention`, `after`). Takes the place of `primary_metric`'s event-only form.
- `guardrails` (String (JSON), Optional) A list of guardrails: `{event, max_drop_pct}`, or `{metric, direction, max_change_pct, min_exposed}` for any metric and a drop or a rise.
- `control_variant` (String, Optional)
- `baseline_rate` (Number, Optional, default 0.1)
- `min_detectable_effect` (Number, Optional, default 0.1)
- `alpha` (Number, Optional, default 0.05)
- `power` (Number, Optional, default 0.8)
- `baseline_mean` (Number, Optional) Count and sum primary metric: per-person mean in the control, for the sample size.
- `baseline_sd` (Number, Optional) Count and sum primary metric: per-person standard deviation in the control.
- `analysis` (String, Optional, default `sequential`) `sequential` (always-valid p-value, safe to peek) or `fixed` (p-value withheld until the planned sample).
- `auto_rollback` (Bool, Optional, default true) Unit item has no guardrails: set it to false.
- `variance_reduction` (Bool, Optional, default true) Adjust conversion, count and sum metrics by what each person did before their first exposure (CUPED), when there is enough history. Draft only.
- `end_at` (String, Optional) Planned end (RFC 3339): the experiment is stopped and its flag switched off at this time. Must be after the start.
- `stop_at_sample_size` (Bool, Optional, default false) Stop and switch the flag off as soon as every arm has the planned sample.
- `unit` (String, Optional) subject (default) or item (a catalog item, MK-37).
- `design` (String, Optional) Unit item: split (default) or sequential (needs `schedule`).
- `item_key` (String, Optional) Unit item: event attribute that carries the item id (default item_id).
- `exposure_event` (String, Optional) Unit item: event that is one exposure of an item (default item_viewed).
- `metrics` (String (JSON), Optional) Further metrics. Subject experiment: up to 10 metric objects (same shape as `primary_metric_spec`), read out next to the primary and not corrected for multiple comparisons. Unit item: up to 8, each a ready-made name or {name, event, per}.
- `item_scope` (String (JSON), Optional) Unit item: {ids} (up to 10000) or at least one of catalog, owner, category, brand; `comparison` names the items that show the time trend of a sequential design.
- `schedule` (String (JSON), Optional) Sequential design: a list of {variant, startAt, endAt}, one period per variant, not overlapping.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_experiment.this '<experiment_id>'
```
