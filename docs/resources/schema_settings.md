---
page_title: "bivrotha_schema_settings Resource - bivrotha"
subcategory: ""
description: |-
  Schema settings of one event name: allowed schema changes, sensitive fields and the attributes that make one fact. Destroy restores the defaults.
---

# bivrotha_schema_settings (Resource)

Schema settings of one event name (EV-4, EV-5): which schema changes are allowed and which
top-level attributes are sensitive, with the purposes allowed to keep each. The edge drops a
sensitive attribute for every other purpose. Destroy restores the defaults (`major`, nothing
sensitive, no `unique_by`).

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
```

## Schema

### Arguments

- `event_name` (String, Required, forces replacement)
- `compatibility` (String, Optional) `none` (frozen), `minor` (additive only) or `major`
  (default; a breaking change bumps the version).
- `sensitive` (String (JSON), Optional) Attribute to the purposes allowed to keep it.
- `unique_by` (List of String, Optional) Up to 5 attributes whose values make one fact (natural-key
  dedupe). Leaving it out clears the list.

### Read-Only

- `id` (String) Resource id (the event name).

## Import

```shell
terraform import bivrotha_schema_settings.this '<event_name>'
```
