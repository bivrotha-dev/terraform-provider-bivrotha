---
page_title: "bivrotha_property_origins Resource - bivrotha"
subcategory: ""
description: |-
  The origins besides websites that may use a property's public key: browser extensions, desktop webviews, native apps. The list is the whole set, and destroy removes them all.
---

# bivrotha_property_origins (Resource)

The origins besides websites that may use a property's public key: browser extensions (`chrome-extension://<id>`), desktop webviews (`tauri://localhost`), the literal `native` (apps send no `Origin` header) and `null` (dev properties only). The list is the whole set, and destroy removes them all. A prod property needs the environment confirmed: set `confirm_environment = "prod"` on the provider.

API: GET/PUT `/api/v1/properties/{id}/origins`.

## Example Usage

```terraform
resource "bivrotha_property_origins" "desktop" {
  property_id = bivrotha_property.app.id
  origins     = ["native", "tauri://localhost"]
}
```

## Schema

### Arguments

- `property_id` (String, Required, forces replacement) Property id.
- `origins` (List of String, Required) Origins, in alphabetical order (the API returns them sorted). At most 50.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_property_origins.this '<property_id>'
```
