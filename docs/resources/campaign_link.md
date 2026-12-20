---
page_title: "bivrotha_campaign_link Resource - bivrotha"
subcategory: ""
description: |-
  A campaign link: a ref that names a declared touch type and an id; any event whose page URL carries ?bv_ref=<ref> records that touch.
---

# bivrotha_campaign_link (Resource)

A campaign link (MK-57): a ref that names a declared touch type and an id. Any event whose page URL carries `?bv_ref=<ref>`, from a browser or a server, records that touch. A ref names a campaign, a partner or a placement, never a person. The type, id and destination never change (a change recreates the link under another ref); destroy archives the link, and its ref is never reused.

API: GET/POST/PATCH/DELETE `/api/v1/links`.

## Example Usage

```terraform
resource "bivrotha_campaign_link" "giveaway" {
  ref             = "dec-giveaway"
  touch_type      = "giveaway"
  touch_id        = "g1"
  campaign        = "dec"
  destination_url = "https://example.com/win"
}
```

## Schema

### Arguments

- `ref` (String, Required, forces replacement) The ref, 6-64 characters of A-Z a-z 0-9 _ . ~ -.
- `touch_type` (String, Required, forces replacement) A touch type declared with bivrotha_attribution_touch_type.
- `touch_id` (String, Required, forces replacement) The partner, giveaway, creator or placement the link records; never a person.
- `campaign` (String, Optional) Campaign name recorded on the touch.
- `meta` (String, Optional) Up to 20 string keys (use `jsonencode`); a report groups by one with groupBy=meta.<key>.
- `property_id` (String, Optional, forces replacement) Limit the link to one property.
- `destination_url` (String, Optional, forces replacement) http(s) URL the link lands on; `url` is it with bv_ref added.
- `expires_at` (String, Optional) RFC 3339 time after which the link records no touch; the ref never expires without it.

### Read-Only

- `id` (String) Resource id.
- `url` (String) The destination with ?bv_ref added, when destination_url is set.

## Import

```shell
terraform import bivrotha_campaign_link.this '<ref>'
```
