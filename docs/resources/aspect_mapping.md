---
page_title: "bivrotha_aspect_mapping Resource - bivrotha"
subcategory: ""
description: |-
  Which standard aspect a field of this org's events is.
---

# bivrotha_aspect_mapping (Resource)

Which standard aspect a field of your events is, so you keep your own field names. The engine reads
the value at `source_path` of the event named `event` (or of every event, `*`) as the aspect, turns it
through `value_map`, and converts numbers from `unit` to the aspect's unit. The field stays on the
event, and an aspect the event sends itself wins over a mapping. Each apply replaces the whole
mapping; changing `event`, `source_path` or `aspect` recreates it. Destroy stops the mapping; values
already on profiles stay.

`POST /api/v1/aspects/suggest` (or `bivrotha aspects suggest`) proposes the aspect and the `value_map`
for each of your fields.

API: PUT/GET/DELETE `/api/v1/aspects/mappings`.

Import with `<event>|<source_path>|<aspect>`, e.g.
`terraform import bivrotha_aspect_mapping.ship_mode 'listing_created|/shipMode|marketplace_seller.fulfilment_method'`.

## Example Usage

```terraform
# Read the field shipMode of listing_created events as the standard fulfilment aspect.
resource "bivrotha_aspect_mapping" "ship_mode" {
  event       = "listing_created"
  source_path = "/shipMode"
  aspect      = "marketplace_seller.fulfilment_method"
  value_map   = jsonencode({ self = "self_ship", drop = "dropship" })
}

# Numbers in your unit become the aspect's unit (height in inches -> centimetres), for every event.
resource "bivrotha_aspect_mapping" "height" {
  event       = "*"
  source_path = "/body/height"
  aspect      = "demographics.height_cm"
  unit        = "inch"
}
```

## Schema

- `event` (String, Required) The event name the mapping applies to, or `*` for every event. Changing it recreates the mapping.
- `source_path` (String, Required) JSON pointer of the field in the event's attributes, like `/shipMode`. Changing it recreates the mapping.
- `aspect` (String, Required) The aspect key, e.g. `marketplace_seller.fulfilment_method`. Changing it recreates the mapping.
- `value_map` (String, JSON) Use `jsonencode`: your value to the aspect's enum value. Only for `enum` and `multi_enum` aspects; every target must be a value of the aspect (the API answers 400 `body.valueMap` rule `enum` otherwise).
- `unit` (String) The unit of your numbers, converted to the aspect's unit: `mm`, `cm`, `m`, `km`, `inch`, `ft`, `yards`, `g`, `kg`, `lb`, `oz`, `ms`, `seconds`, `minutes`, `hours`, `days`, `weeks`, `months`, `years`, `currency`, `currency_minor`, `percent`, `ratio`, `celsius`, `fahrenheit`, `GB`, `TB`, `watts`, `kW`, `sqm`, `sqft` or `ha`. It must convert to the aspect's own unit (400 `body.unit` rule `unit` otherwise).
- `updated_at` (String, Read-only) When the mapping last changed.
- `id` (String, Read-only) `<event>|<source_path>|<aspect>`.
