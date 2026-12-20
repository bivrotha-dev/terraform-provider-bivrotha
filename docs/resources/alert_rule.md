---
page_title: "bivrotha_alert_rule Resource - bivrotha"
subcategory: ""
description: |-
  An alert rule (OP-77): how one alert kind behaves for the org or for one property.
---

# bivrotha_alert_rule (Resource)

An alert rule (OP-77): how one alert kind behaves for the org or for one property: on/off, threshold, reading window, severity, mute and re-notify interval. Without `property_id` it is the org's rule, which every property inherits unless it has its own. An argument left out uses the default of the kind (`GET /api/v1/observability/rules` lists them). Privacy alerts (`sensitive_detected`, `small_cohort_extraction`, `key_exposure`) can be muted but not disabled. Destroy removes the override.

API: GET/PUT/DELETE `/api/v1/observability/rules`.

## Example Usage

```terraform
# A property that averages 20 events an hour is too small for the default (100): alert when it stops.
resource "bivrotha_alert_rule" "small_site_silent" {
  kind        = "volume_zero"
  property_id = bivrotha_property.shop.id
  threshold   = 10
}

# Org-wide: send a still-firing destination failure again every 30 minutes.
resource "bivrotha_alert_rule" "destinations_renotify" {
  kind             = "destination_failures"
  renotify_minutes = 30
}
```

## Schema

### Arguments

- `kind` (String, Required) The alert kind, e.g. `volume_zero` or `destination_failures`. Changing it creates a new rule.
- `property_id` (String, Optional) The property the rule is for; without it the rule is the org's. Changing it creates a new rule.
- `enabled` (Boolean, Optional) `false` switches the kind off (not for privacy alerts). Default true.
- `threshold` (Number, Optional) What the kind compares with (for `volume_zero` the events of a usual window below which a property is too small to judge). Only for kinds that have one.
- `window_minutes` (Number, Optional) The reading window in minutes (5 to 1440); under 60 reads the 5-minute counters. Volume and quarantine kinds only.
- `severity` (String, Optional) `info`, `warning` or `critical`, in place of the kind's own.
- `muted_until` (String, Optional) RFC 3339 time in UTC (`2026-12-20T00:00:00Z`): no alert of the kind before it.
- `renotify_minutes` (Number, Optional) Send a still-firing alert again every this many minutes (15 to 10080); without it the org's default, else once.

### Read-Only

- `id` (String) Resource id: `<property id or org>/<kind>`.

## Import

```shell
terraform import bivrotha_alert_rule.this '<propertyId|org>/<kind>'
```
