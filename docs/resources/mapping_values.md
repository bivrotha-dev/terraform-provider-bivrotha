---
page_title: "bivrotha_mapping_values Resource - bivrotha"
subcategory: ""
description: |-
  The value map of one field: your values mapped to public taxonomy nodes, so events and catalog items become interests.
---

# bivrotha_mapping_values (Resource)

The value map of one field: your values mapped to public taxonomy nodes (up to 5000), so events and catalog items become interests. With `event_name` the field is an attribute of that event; without it, a catalog item field (`category` or `brand`). Values are compared without case, spacing or punctuation. Apply replaces the map the field held; destroy removes every entry.

API: GET/PUT `/api/v1/mappings/values`.

## Example Usage

```terraform
resource "bivrotha_mapping_values" "categories" {
  field = "category"
  map = jsonencode({
    "Running shoes" = "sports.running"
    "Trail shoes"   = "sports.hiking"
  })
}
```

## Schema

### Arguments

- `event_name` (String, Optional, forces replacement) The event the field belongs to. Unset: a catalog item field.
- `field` (String, Required, forces replacement) The attribute: category, or a JSON pointer such as /product/type; with no event_name, category or brand.
- `map` (String, Required) JSON object (use `jsonencode`) of your value to a taxonomy node id, up to 5000 entries.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_mapping_values.this '<event_name>|<field>'
```
