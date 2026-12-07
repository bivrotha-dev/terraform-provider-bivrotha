---
page_title: "bivrotha_source Resource - bivrotha"
subcategory: ""
description: |-
  An event source: a write key. Destroy revokes the key.
---

# bivrotha_source (Resource)

An event source: a write key. Destroy revokes the key.

API: POST/GET `/api/v1/sources`, PUT/DELETE `/api/v1/sources/{id}`.

## Example Usage

```terraform
resource "bivrotha_source" "web" {
  name        = "website"
  property_id = bivrotha_property.web.id
  tags        = ["web", "prod"]
}

output "write_key" {
  value     = bivrotha_source.web.write_key
  sensitive = true
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement) Source name.
- `property_id` (String, Optional) Property the key is bound to.
- `tags` (Set of String, Optional)

### Read-Only

- `id` (String) Key id.
- `prefix` (String) Public key prefix.
- `write_key` (String, Sensitive) The secret, returned only at creation (empty after import).

## Import

Import by the key id:

```shell
terraform import bivrotha_source.example <id>
```
