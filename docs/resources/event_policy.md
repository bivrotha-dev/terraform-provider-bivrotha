---
page_title: "bivrotha_event_policy Resource - bivrotha"
subcategory: ""
description: |-
  Event policy of one property: schema mode, PII mode and per-event sampling and daily budgets. Destroy restores the defaults.
---

# bivrotha_event_policy (Resource)

Event policy of one property: schema mode, PII mode and per-event sampling and daily budgets
(EV-3, EV-5, EV-13). The edge applies it within about 30 seconds. Destroy restores the defaults
(`warn`, `flag`, no rules).

API: GET/PUT `/api/v1/events/policy?propertyId=`.

## Example Usage

```terraform
resource "bivrotha_event_policy" "shop" {
  property_id = bivrotha_property.shop.id
  schema_mode = "quarantine"
  pii_mode    = "redact"
  rules = jsonencode({
    "*"       = { sampleRate = 1 }
    page_view = { sampleRate = 0.25 }
    search    = { dailyBudget = 50000 }
  })
}
```

## Schema

### Arguments

- `property_id` (String, Required, forces replacement)
- `schema_mode` (String, Optional) `off`, `warn` (default), `quarantine` or `reject`.
- `pii_mode` (String, Optional) `off`, `flag` (default), `redact` or `block`.
- `rules` (String (JSON), Optional) Event name (or `*`) to `{sampleRate, dailyBudget}`.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_event_policy.this '<property_id>'
```
