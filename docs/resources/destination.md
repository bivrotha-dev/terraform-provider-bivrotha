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
```

## Schema

### Arguments

- `catalog_id` (String, Required) Catalog entry, e.g. `webhook`.
- `name` (String, Required)
- `config` (Map of String, Required, Sensitive) Connector settings. The API exposes only per-key SHA-256 digests, so out-of-band changes are detected by digest.
- `enabled` (Boolean, Optional) Defaults to `true`.

### Read-Only

- `dashboard_url` (String) Absolute dashboard URL of this resource. Read-only.
- `id` (String) Destination id.

## Import

Import by the destination id (re-apply `config` after import):

```shell
terraform import bivrotha_destination.example <id>
```
