---
page_title: "bivrotha_event_policy Resource - bivrotha"
subcategory: ""
description: |-
  Event policy of one property: schema mode, PII mode, session timeout and per-event sampling and daily budgets. Destroy restores the defaults.
---

# bivrotha_event_policy (Resource)

Event policy of one property: schema mode, PII mode and per-event sampling and daily budgets
(EV-3, EV-5, EV-13). The edge applies it within about 30 seconds. Destroy restores the defaults
(`warn`, `flag`, 1800 seconds, no rules).

API: GET/PUT `/api/v1/events/policy?propertyId=`.

## Example Usage

```terraform
resource "bivrotha_event_policy" "shop" {
  property_id = bivrotha_property.shop.id
  schema_mode = "quarantine"
  pii_mode    = "redact"
  session_timeout_seconds = 900
  late_events = jsonencode({
    journeysMaxAgeSeconds     = 3600
    destinationsMaxAgeSeconds = 3600
  })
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
- `session_timeout_seconds` (Number, Optional) Inactivity in seconds that ends a session, 60 to 86400 (default 1800). See [Sessions](/docs/concepts/sessions).
- `late_events` (String (JSON), Optional) When an old event is late and what it may trigger (EV-25),
  written with `jsonencode`: `lateAfterSeconds` (60 to 86400, default 3600), `action` (`mark` or
  `profile_only`), `journeysMaxAgeSeconds` (60 to 34128000; replaces `lateAfterSeconds`: an event
  older than this starts no journey) and `destinationsMaxAgeSeconds` (60 to 34128000; an event older
  than this is not sent to ads, crm, chat or automation destinations; unset or `null` = no limit).
  See [Late events](/docs/concepts/late-events).
- `unknown_events` (String, Optional) What to do with an event no schema covers: `allow`, `warn`,
  `quarantine` or `reject`. Unset follows `schema_mode` (EV-58).
- `unregistered_fields` (String, Optional) What to do with fields an event's schema does not list:
  `allow`, `warn`, `quarantine` or `reject`. Unset follows `schema_mode` (EV-58).
- `rules` (String (JSON), Optional) Event name (or `*`) to `{sampleRate, dailyBudget, schemaMode,
  piiMode}`. `schemaMode` (`off`, `warn`, `quarantine`, `reject`) and `piiMode` (`off`, `flag`,
  `redact`, `block`) are that event's own and win over the property's.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_event_policy.this '<property_id>'
```
