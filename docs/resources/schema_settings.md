---
page_title: "bivrotha_schema_settings Resource - bivrotha"
subcategory: ""
description: |-
  Schema settings of one event name: allowed schema changes and sensitive fields. Destroy restores the defaults.
---

# bivrotha_schema_settings (Resource)

Schema settings of one event name (EV-4, EV-5): which schema changes are allowed and which
top-level attributes are sensitive, with the purposes allowed to keep each. The edge drops a
sensitive attribute for every other purpose. Destroy restores the defaults (`major`, nothing
sensitive).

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
}
```

## Schema

### Arguments

- `event_name` (String, Required, forces replacement)
- `compatibility` (String, Optional) `none` (frozen), `minor` (additive only) or `major`
  (default; a breaking change bumps the version).
- `sensitive` (String (JSON), Optional) Attribute to the purposes allowed to keep it.

### Read-Only

- `id` (String) Resource id (the event name).

## Import

```shell
terraform import bivrotha_schema_settings.this '<event_name>'
```
