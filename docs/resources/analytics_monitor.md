---
page_title: "bivrotha_analytics_monitor Resource - bivrotha"
subcategory: ""
description: |-
  A monitor that alerts when something changes (AN-7, RC-89): the volume of an event, or the quality of recommendations.
---

# bivrotha_analytics_monitor (Resource)

A monitor that alerts when something changes (AN-7, RC-89): the volume of an event (metric `event_volume`: it drops to zero or spikes), or the quality of recommendations (`rec_fallback_share`, `rec_ctr_drop`, `catalog_stale`, `rec_fold_late`). It is checked every 5 minutes and alerts once when it changes into an alerting state.

API: GET/POST/PATCH/DELETE `/api/v1/analytics/monitors`.

## Example Usage

```terraform
# Alert when more than half of the home slot's answers in the last hour were fallbacks.
resource "bivrotha_analytics_monitor" "home_fallbacks" {
  name   = "home fallback share"
  metric = "rec_fallback_share"
  params = jsonencode({
    slot        = "home"
    threshold   = 0.5
    windowHours = 1
    minAnswers  = 100
  })
  channels = jsonencode([{ kind = "webhook", url = "https://hooks.example.com/bivrotha" }])
}

# Alert when the shop catalog has had no write for an hour.
resource "bivrotha_analytics_monitor" "shop_stale" {
  name     = "shop catalog stale"
  metric   = "catalog_stale"
  params   = jsonencode({ catalog = "shop", minutes = 60 })
  channels = jsonencode([{ kind = "email", to = "data@example.com" }])
}

# The original monitor: an event dropping to zero or spiking.
resource "bivrotha_analytics_monitor" "purchases" {
  name     = "purchases"
  event    = "purchase"
  channels = jsonencode([{ kind = "email", to = "data@example.com" }])
}
```

## Schema

### Arguments

- `name` (String, Required) Monitor name.
- `channels` (String, Required) Where alerts go as JSON (use `jsonencode`): a list of `{kind = "email", to}` or `{kind = "webhook", url}`, 1-10.
- `metric` (String, Optional) `event_volume`, `rec_fallback_share`, `rec_ctr_drop`, `catalog_stale` or `rec_fold_late`. Default `event_volume`.
- `params` (String, Optional) The metric's settings as JSON (use `jsonencode`): `rec_fallback_share` {slot, threshold 0..1, windowHours, minAnswers, fallback}; `rec_ctr_drop` {slot, strategy, dropPct 1..100, minShown}; `catalog_stale` {catalog, minutes 5..10080}; `rec_fold_late` {minutes 10..1440}. Empty for `event_volume`.
- `event` (String, Optional) `event_volume` only: the event name watched.
- `property_id` (String, Optional) `event_volume` only: only events of this property.
- `rule` (String, Optional) `event_volume` only: `drop_to_zero`, `spike` or `both`. Default `both`.
- `factor` (Number, Optional) `event_volume` only: a spike is this many times the usual volume (1.1-100). Default 2.
- `window_hours` (Number, Optional) `event_volume` only: window size in hours, 1-24. Default 1.
- `min_baseline` (Number, Optional) `event_volume` only: a usual volume below this is too quiet to judge. Default 5.
- `paused` (Boolean, Optional) Stops checks and alerts while true. Default `false`.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_analytics_monitor.this '<monitorId>'
```
