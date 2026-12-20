---
page_title: "bivrotha_attribution_touch_type Resource - bivrotha"
subcategory: ""
description: |-
  A touch type attribution credits besides UTM, click-id and referrer touches: a partner, a referral or affiliate code, a creator link.
---

# bivrotha_attribution_touch_type (Resource)

A touch type attribution credits besides UTM, click-id and referrer touches (MK-53): a partner, a referral or affiliate code, a creator link. The id of a touch is read from a URL parameter, an event attribute or a named event; a `touch` event feeds any type. Destroy removes the type; its stored touches stay until they expire.

API: GET/PUT/DELETE `/api/v1/analytics/attribution/touch-types`.

## Example Usage

```terraform
resource "bivrotha_attribution_touch_type" "partner" {
  name          = "partner"
  url_param     = "p"
  lookback_days = 60
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement) Type name (`^[a-z][a-z0-9_]{0,31}$`); not marketing or exposure.
- `url_param` (String, Optional) A query parameter of the page URL that names the id, such as p.
- `attribute` (String, Optional) An event attribute (dotted path) that names the id, such as promo.code.
- `event_name` (String, Optional) An event whose every occurrence is a touch of this type; the id is read from id_attr.
- `id_attr` (String, Optional) Where event_name events carry the id. Defaults to `id`.
- `campaign_attr` (String, Optional) Where the campaign of a touch is read from. Defaults to `campaign`.
- `lookback_days` (Number, Optional) Days a touch can still be credited with a conversion, 1-365. Defaults to `30`.
- `weight` (Number, Optional) The share of a model's credit a touch can take, above 0 up to 1. Defaults to `1`.
- `exposure` (Boolean, Optional) A view with no click (MK-60): fed by event_name only, credited only when a report asks for exposure. Set lookback_days (at most 30), weight and profile_trait explicitly: the 1-day, 0.25 and false defaults of an exposure apply only when the API is called without them. Defaults to `false`.
- `profile_trait` (Boolean, Optional) Keep the first touch of the type on the profile as acquired.<name>.id, .campaign and .at. Defaults to `true`.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_attribution_touch_type.this '<name>'
```
