---
page_title: "bivrotha_aspect_override Resource - bivrotha"
subcategory: ""
description: |-
  This org's override of one standard aspect.
---

# bivrotha_aspect_override (Resource)

This org's override of one standard aspect: disable it, relabel it, change its purposes or explicit
consent, its half-life, add enum values and value aliases, or keep it out of interest inference. Every
unset attribute keeps the standard value (each apply replaces the whole override). Special-category aspects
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

resource "bivrotha_aspect_override" "item_condition" {
  key            = "marketplace_buyer.preferred_item_condition"
  half_life_days = 30
  extra_values   = ["new_with_tags"]
  value_aliases  = jsonencode({ nwt = "new_with_tags" })
  inferable      = false
}
```

## Schema

- `key` (String, Required) Aspect key (`domain.name`). Changing it recreates the override.
- `disabled` (Boolean) Turn the aspect off for this org. Default false.
- `label` (String) Label shown instead of the standard one.
- `purposes` (List of String) Purposes instead of the standard ones.
- `explicit_consent` (Boolean) Require explicit consent.
- `half_life_days` (Number) Days for the value's confidence to halve, 1 to 3650. A sensitive or special-category aspect can only be shortened. Unset = the standard half-life.
- `extra_values` (List of String) Members this org adds to an `enum` or `multi_enum` aspect (`a-z`, `0-9`, `_`; up to 100). Never a standard value or a standard alias.
- `value_aliases` (String, JSON) Use `jsonencode`: your spelling to the value it means. Keys must be lower-case (matching ignores case), at most 200, and each target is a standard value or one of `extra_values`.
- `inferable` (Boolean) `false` keeps the value stored and usable in audiences but out of interest inference. Unset = true.
- `etag` (String, Read-only) ETag of the aspect when last read; sent as `If-Match` on change and destroy (a 412 means it changed since: refresh and apply again).
- `updated_at` (String, Read-only) When the override last changed.
- `id` (String, Read-only) The aspect key.
