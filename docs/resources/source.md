---
page_title: "bivrotha_source Resource - bivrotha"
subcategory: ""
description: |-
  An event source: a backend with a write key, or one shipped client with a public key of its own. Destroy revokes its keys.
---

# bivrotha_source (Resource)

An event source: a backend with a write key, or one shipped client with a public key of its own. Destroy revokes its keys.

API: POST/GET `/api/v1/sources`, PUT/DELETE `/api/v1/sources/{id}`. The controls are written with a PUT right after the create.

## Example Usage

```terraform
resource "bivrotha_source" "web" {
  name        = "website"
  property_id = bivrotha_property.web.id
  tags        = ["web", "prod"]
}

output "write_key" {
  value     = bivrotha_source.web.write_key
  sensitive = true
}

# One public key per shipped client: a leaked key or a broken build is switched off alone.
resource "bivrotha_source" "ios" {
  name        = "ios"
  kind        = "public"
  property_id = bivrotha_property.web.id
  app_ids     = ["com.example.app"]
}

resource "bivrotha_source" "extension" {
  name            = "extension"
  kind            = "public"
  property_id     = bivrotha_property.web.id
  allowed_origins = ["chrome-extension://abcdefghijklmnopabcdefghijklmnop"]
}

# One system, narrowed: it may send three kinds of event, from one network, at most 50 requests a second.
resource "bivrotha_source" "billing" {
  name            = "billing"
  property_id     = bivrotha_property.web.id
  allowed_events  = ["invoice_paid", "invoice_failed", "refund_*"]
  allowed_ips     = ["203.0.113.0/24"]
  rate_per_second = 50
  schema_mode     = "reject"
}
```

## Schema

### Arguments

- `name` (String, Required) Source name. Renaming keeps the source id, so counters and history follow it.
- `kind` (String, Optional, forces replacement) `server` (default): a backend with a write key. `public`: one shipped client with a public key of its own; needs `property_id`.
- `property_id` (String, Optional) Property the source belongs to. Required for `public`.
- `tags` (Set of String, Optional)
- `allowed_origins` (Set of String, Optional) Public sources: domains (`example.com`, `*.example.com`) or whole origins (`chrome-extension://<id>`) the key may be used from. Empty: the property's domains.
- `app_ids` (Set of String, Optional) Public sources: bundle ids, package names or extension ids accepted in the `X-Bivrotha-App` header.
- `paused` (Boolean, Optional, default `false`) `true`: the edge refuses every write of the source with `403 source_paused`.
- `allowed_events` (Set of String, Optional) Event names the source may send: exact names or a prefix ending in `*` (`invoice_*`). `identify`, `traits` and `group` count as names. Empty: every event.
- `schema_mode` (String, Optional) `off`, `warn`, `quarantine` or `reject`: the schema mode of the property's event policy for this source's events. Unset: the property's.
- `rate_per_second` (Number, Optional) Requests per second the source may send (`429 rate_limited`, scope `source`). Unset: only the property's limits.
- `daily_budget` (Number, Optional) Events per UTC day over all event names. Unset: no budget.
- `allowed_ips` (Set of String, Optional) Server sources: addresses or CIDRs the key may be used from; others get `403 ip_not_allowed`. Empty: any.
- `test_mode` (Boolean, Optional, default `false`) `true`: the source's events go to the test lane.
- `skew_correction` (Boolean, Optional, default `true`) `false`: the edge ignores `sentAt` for this source.

### Read-Only

- `dashboard_url` (String) Absolute dashboard URL of this resource. Read-only.
- `id` (String) Source id.
- `prefix` (String) Server sources: prefix of the current write key.
- `public_key` (String) Public sources: the key the client ships with.
- `write_key` (String, Sensitive) The secret, returned only at creation (empty after import).

## Import

Import by the source id:

```shell
terraform import bivrotha_source.example <id>
```
