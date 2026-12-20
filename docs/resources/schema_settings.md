---
page_title: "bivrotha_schema_settings Resource - bivrotha"
subcategory: ""
description: |-
  Schema settings of one event name: allowed schema changes, sensitive fields, item fields and the attributes that make one fact. Destroy restores the defaults.
---

# bivrotha_schema_settings (Resource)

Schema settings of one event name (EV-4, EV-5): which schema changes are allowed and which
top-level attributes are sensitive, with the purposes allowed to keep each. The edge drops a
sensitive attribute for every other purpose. `subject_matter` (CS-59) marks the fields that
describe an item, not the person: a sensitive word in a product title then keeps the event, and
nothing is inferred from that field. Destroy restores the defaults (`major`, nothing sensitive,
every field describes the person, no `unique_by`).

`unique_by` is natural-key dedupe (EV-18): the edge joins the values of these attributes into a
dedupe key for every event of this name that carries none, and a second event with the same key is
a duplicate of the first. Each attribute must be a required scalar field of the event's schema.

API: GET/PUT `/api/v1/schemas/settings`.

## Example Usage

```terraform
resource "bivrotha_schema_settings" "purchase" {
  event_name    = "purchase"
  compatibility = "minor"
  sensitive = jsonencode({
    email = ["support"]
    phone = []
  })
  unique_by = ["order_id"]
}

# fields that describe an item: a listing title with the word "kids" is not held back
resource "bivrotha_schema_settings" "listing_view" {
  event_name = "listing_view"
  subject_matter = jsonencode({
    title         = "item"
    category      = "item"
    "items.brand" = "item"
  })
}
```

## Schema

### Arguments

- `event_name` (String, Required, forces replacement)
- `property_id` (String, Optional, forces replacement) The property these settings are for
  (EV-57). Unset: org-wide. A property's own row of an event replaces the org's for that property.
- `compatibility` (String, Optional) `none` (frozen), `minor` (additive only) or `major`
  (default; a breaking change bumps the version).
- `sensitive` (String (JSON), Optional) Attribute to the purposes allowed to keep it.
- `subject_matter` (String (JSON), Optional) Attribute path to `"item"`: the field describes a
  thing, not the person. Top-level names or dotted paths; array items are written without an index
  (`items.brand`). `event_name = "*"` is the default row for every event.
- `unique_by` (List of String, Optional) Up to 5 attributes whose values make one fact (natural-key
  dedupe). Leaving it out clears the list.
- `interest_signal` (String, Optional) How much events of this name build interest (PF-18): `none`,
  `weak`, `normal` (default) or `strong`. `none` keeps the event and builds no interest, session or
  action, as for a listing created by a seller.
- `interest_signal_by_role` (String (JSON), Optional) `context.role` to `none`, `weak`, `normal` or
  `strong`, overriding `interest_signal` for that role. Roles `staff` and `support` build no
  interest unless set here.

### Read-Only

- `id` (String) Resource id: the event name, or `<property_id>/<event_name>` for a property's row.

## Import

```shell
terraform import bivrotha_schema_settings.this '<event_name>'
terraform import bivrotha_schema_settings.on_shop '<property_id>/<event_name>'
```
