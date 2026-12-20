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

  # the PII guard (EV-65, EV-66)
  pii_kinds = jsonencode({ secret = "redact", email = "flag" })
  pii_rules = jsonencode([
    { name = "order_ref", pattern = "ORD-[0-9]{8}", action = "flag" },
  ])
  pii_allow        = ["attributes.support_email"]
  url_strip_params = ["token", "code", "sid"]
  pii_subject_ids  = "block"
}
```

## Schema

### Arguments

- `property_id` (String, Required, forces replacement)
- `schema_mode` (String, Optional) `off`, `warn` (default), `quarantine` or `reject`.
- `pii_mode` (String, Optional) `off`, `flag`, `redact` (default) or `block`. New properties start on `redact`.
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
- `clock_skew` (String (JSON), Optional) How `sentAt` corrects `occurredAt` (EV-28): `{correct, maxSeconds}`.
  `correct` (default `true`) false accepts `sentAt` and ignores it; `maxSeconds` (60 to 2592000,
  default 86400) is the largest clock difference corrected, past which the event keeps its
  `occurredAt` and the receipt says `skewIgnored`. Use `jsonencode`.
- `oversize` (String, Optional) What to do with a string over 4096 characters: `reject` (default) refuses the event,
  `truncate` cuts the string and the receipt warns with rule `truncated` (EV-43).
- `rules` (String (JSON), Optional) Event name (or `*`) to `{sampleRate, dailyBudget, schemaMode,
  piiMode}`. `schemaMode` (`off`, `warn`, `quarantine`, `reject`) and `piiMode` (`off`, `flag`,
  `redact`, `block`) are that event's own and win over the property's.
- `pii_kinds` (String (JSON), Optional) Per-kind action that overrides `pii_mode`: `email`, `phone`,
  `card`, `secret` or `ip` to `off`, `flag`, `redact` or `block` (EV-65).
- `pii_rules` (String (JSON), Optional) Your own PII patterns, at most 20: a list of `{name, pattern,
  action}`. `name` is lower case (`a-z`, `0-9`, `_`), `pattern` is RE2 (no lookaround or
  backreferences; the API refuses them with `invalid_pattern`), `action` is `off`, `flag`, `redact`
  or `block`. A match reports as `pii:<name>` (EV-65).
- `pii_allow` (List of String, Optional) Field paths the PII guard skips, at most 200:
  `attributes.support_email`, `attributes.items[].contact`, `context.pageUrl`, `eventName`. `*`
  matches one segment (EV-65).
- `url_strip_params` (List of String, Optional) Query and fragment parameters removed from
  `context.pageUrl` and `context.referrer`, at most 50, case-insensitive. Unset uses the default list
  (`email`, `e-mail`, `token`, `code`, `key`, `password`, `auth`, `access_token`, `id_token`,
  `session`); an empty list turns stripping off (EV-66).
- `pii_subject_ids` (String, Optional) What an email-shaped `subject.accountId` or
  `propertyIdScoped` does: `warn` (default) or `block` (EV-66).
- `refunded_purchases` (String, Optional) What a fully refunded or cancelled purchase counts for
  (EV-107): `count` (default) keeps it a conversion; `exclude` leaves it out of experiments, funnels,
  attribution, lookalike seeds and outcomes, prediction labels and recommendation signals. Revenue and
  lifetime value are net of refunds either way.
- `revenue_refunds_by` (String, Optional) The period the revenue report puts a refund in (EV-106):
  `purchase` (default, that of its purchase) or `refund` (that of the refund's own date).

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_event_policy.this '<property_id>'
```
