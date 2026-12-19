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
- `property_ids` (Set of String, Optional) Property ids it applies to. Empty (the default): every property.
- `sources` (Set of String, Optional) Source keys it applies to. Empty: every source.
- `connectors` (Set of String, Optional) Connector catalog ids it applies to. Empty: every connector.
- `order` (Number, Optional) Place in the chain: ascending, ties by name, 0 to 10000. Defaults to 100. A new version keeps its place.

A transformation runs after the schema check and the sensitivity scan, before the consent decision. All matching transformations run by `order`, then name; an event must match every scope that is set. In `dsl` a `drop_event` op, and in `js` a `return null`, discard the event on purpose.

### Read-Only

- `id` (String) Same as `name`.
- `version` (Number) Active version.

## Import

Import by the name:

```shell
terraform import bivrotha_transformation.example <name>
```
