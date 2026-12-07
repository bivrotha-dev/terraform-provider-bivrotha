---
page_title: "bivrotha_transformation Resource - bivrotha"
subcategory: ""
description: |-
  An event transformation (DSL ops or JavaScript). Each change publishes a new immutable version; destroy deactivates it.
---

# bivrotha_transformation (Resource)

An event transformation (DSL ops or JavaScript). Each change publishes a new immutable version; destroy deactivates it.

API: POST/GET `/api/v1/transformations`, PUT/DELETE `/api/v1/transformations/{name}`.

## Example Usage

```terraform
resource "bivrotha_transformation" "drop_debug" {
  name       = "drop-debug"
  event_name = "*"
  kind       = "dsl"
  spec       = jsonencode({ ops = [{ op = "remove", path = "/debug" }] })
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement)
- `kind` (String, Required) `dsl` or `js`.
- `event_name` (String, Optional) Defaults to `*`.
- `spec` (String, Optional) JSON object with `ops` (for `dsl`).
- `source` (String, Optional) JavaScript source (for `js`).

### Read-Only

- `id` (String) Same as `name`.
- `version` (Number) Active version.

## Import

Import by the name:

```shell
terraform import bivrotha_transformation.example <name>
```
