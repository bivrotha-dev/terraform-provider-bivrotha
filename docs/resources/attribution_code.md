---
page_title: "bivrotha_attribution_code Resource - bivrotha"
subcategory: ""
description: |-
  A coupon or promotion code that is a touch of its own: an event that carries the code records the touch of its type and id.
---

# bivrotha_attribution_code (Resource)

A coupon or promotion code that is a touch of its own (MK-59): an event that carries the code in coupon or coupons (any case) records the touch of its type and id at its own time, with no click. A code names exactly one touch. Destroy removes the code; touches already recorded stay until they expire.

API: GET/PUT/DELETE `/api/v1/analytics/attribution/codes`.

## Example Usage

```terraform
resource "bivrotha_attribution_code" "stream10" {
  code       = "STREAM10"
  touch_type = "creator"
  touch_id   = "cr_7"
}
```

## Schema

### Arguments

- `code` (String, Required, forces replacement) The code; stored trimmed and lower-cased, so STREAM10 and stream10 are one.
- `touch_type` (String, Required) A touch type declared with bivrotha_attribution_touch_type.
- `touch_id` (String, Required) The creator, partner or campaign the code credits.
- `campaign` (String, Optional) Campaign name recorded on the touch.
- `expires_at` (String, Optional) RFC 3339 time after which the code records no touch.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_attribution_code.this '<code>'
```
