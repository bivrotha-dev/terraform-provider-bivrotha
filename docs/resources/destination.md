---
page_title: "bivrotha_destination Resource - bivrotha"
subcategory: ""
description: |-
  A delivery destination from the integrations catalog.
---

# bivrotha_destination (Resource)

A delivery destination from the integrations catalog.

API: POST/GET `/api/v1/destinations`, PUT/PATCH/DELETE `/api/v1/destinations/{id}`.

## Example Usage

```terraform
resource "bivrotha_destination" "hook" {
  catalog_id = "webhook"
  name       = "Orders webhook"
  config     = { url = "https://example.com/hook" }
  enabled    = true
}

resource "bivrotha_destination" "seller_email" {
  catalog_id   = "webhook.signed"
  name         = "Seller orders"
  config       = { url = "https://example.com/orders", secret = var.orders_secret }
  property_ids = [bivrotha_property.seller.id]
  environments = ["prod"]
  filter       = jsonencode({ all = [{ path = "attributes.total", gt = 0 }] })
}
```

## Schema

### Arguments

- `catalog_id` (String, Required) Catalog entry, e.g. `webhook`.
- `name` (String, Required)
- `config` (Map of String, Required, Sensitive) Connector settings. The API exposes only per-key SHA-256 digests, so out-of-band changes are detected by digest.
- `enabled` (Boolean, Optional) Defaults to `true`.
- `property_ids` (Set of String, Optional) Only events of these properties (ids of the organization) are delivered. Unset delivers every property.
- `environments` (Set of String, Optional) Only events of properties in these environments (`dev`, `staging`, `prod`) are delivered. Unset delivers every environment.
- `filter` (String, Optional) A condition over the event as JSON, for example `jsonencode({ all = [{ path = "attributes.total", gt = 0 }] })`: `path` with one of `eq`, `ne`, `exists`, `absent`, `gt`, `lt`, `in`, `contains`; `not`, `all`, `any`; `audience` (an audience id or name). Paths read `name`, `property_id`, `subject`, `attributes`, `context` and `traits`. At most 4096 bytes. Unset delivers every event.

An event outside the scope is not sent; the delivery log records it as `filtered` with the error `property`, `environment` or `filter`.
- `capture_bodies` (String, Optional) `off`, `failed` or `all`. Unset, a new destination gets `failed` and an existing one keeps its current value. Keeps the redacted request and reply of deliveries for 7 days; reading them needs the `data.export` permission.
- `on_erasure` (String, Optional) `forward` or `none`: whether an erasure or restriction of a person is forwarded to this destination (the vendor's deletion call, or a `subject_erased` / `subject_suppressed` event). Unset, a new destination gets `forward` and an existing one keeps its current value (destinations from before the setting are `none`). A destination at `none` is listed in the request's evidence as not called.
- `delivery_max_per_second` (Number, Optional) Requests per second the destination is sent at most, 0 to 10000 (the API calls it `ratePerSec` too); unset = no limit. A backlog is delivered at this rate instead of being rejected with 429.

- `group_id` (String, Optional) Make it a destination of this group: it receives only events of the group, or of a profile that is a member of it (see `group_match`). Unset makes it an organization-wide destination. The group cannot change, so changing it replaces the destination. An organization may hold 10 destinations per group.
- `group_match` (String, Optional) With `group_id`: `event` (the event names the group), `member` (the profile is a member of the group) or `either` (default). Changing it replaces the destination.

### Read-Only

- `dashboard_url` (String) Absolute dashboard URL of this resource. Read-only.
- `id` (String) Destination id.

## Import

Import by the destination id (re-apply `config` after import):

```shell
terraform import bivrotha_destination.example <id>
```
