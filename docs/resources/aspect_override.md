---
page_title: "bivrotha_aspect_override Resource - bivrotha"
subcategory: ""
description: |-
  This org's override of one standard aspect.
---

# bivrotha_aspect_override (Resource)

This org's override of one standard aspect: disable it, relabel it, or change its purposes or explicit
consent. Unset `label`, `purposes` and `explicit_consent` keep the standard value. Special-category aspects
stay site-only with explicit consent whatever you set. Destroy removes the override (the aspect goes back to
the standard). If the org's plan lacks aspect overrides, apply fails with a message naming the plan needed.

API: PUT/DELETE `/api/v1/aspects/{key}/override`, read via GET `/api/v1/aspects/{key}` (`override: null` = no override).

Import with the aspect key, e.g. `terraform import bivrotha_aspect_override.age_band demographics.age_band`.

## Example Usage

```terraform
resource "bivrotha_aspect_override" "age_band" {
  key      = "demographics.age_band"
  label    = "Age group"
  purposes = ["personalisation", "analytics"]
}

resource "bivrotha_aspect_override" "no_income" {
  key      = "finance.income_band"
  disabled = true
}
```

## Schema

- `key` (String, Required) Aspect key (`domain.name`). Changing it recreates the override.
- `disabled` (Boolean) Turn the aspect off for this org. Default false.
- `label` (String) Label shown instead of the standard one.
- `purposes` (List of String) Purposes instead of the standard ones.
- `explicit_consent` (Boolean) Require explicit consent.
- `etag` (String, Read-only) ETag of the aspect when last read; sent as `If-Match` on change and destroy (a 412 means it changed since: refresh and apply again).
- `updated_at` (String, Read-only) When the override last changed.
- `id` (String, Read-only) The aspect key.
