---
page_title: "bivrotha_source Resource - bivrotha"
subcategory: ""
description: |-
  An event source: a backend with a write key, or one shipped client with a public key of its own. Destroy revokes its keys.
---

# bivrotha_source (Resource)

An event source: a backend with a write key, or one shipped client with a public key of its own. Destroy revokes its keys.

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

# One public key per shipped client: a leaked key or a broken build is switched off alone.
resource "bivrotha_source" "ios" {
  name        = "ios"
  kind        = "public"
  property_id = bivrotha_property.web.id
  app_ids     = ["com.example.app"]
}

resource "bivrotha_source" "extension" {
  name            = "extension"
  kind            = "public"
  property_id     = bivrotha_property.web.id
  allowed_origins = ["chrome-extension://abcdefghijklmnopabcdefghijklmnop"]
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement) Source name.
- `kind` (String, Optional, forces replacement) `server` (default): a backend with a write key. `public`: one shipped client with a public key of its own; needs `property_id`.
- `property_id` (String, Optional) Property the source belongs to. Required for `public`.
- `tags` (Set of String, Optional)
- `allowed_origins` (Set of String, Optional) Public sources: domains (`example.com`, `*.example.com`) or whole origins (`chrome-extension://<id>`) the key may be used from. Empty: the property's domains.
- `app_ids` (Set of String, Optional) Public sources: bundle ids, package names or extension ids accepted in the `X-Bivrotha-App` header.

### Read-Only

- `dashboard_url` (String) Absolute dashboard URL of this resource. Read-only.
- `id` (String) Source id.
- `prefix` (String) Server sources: prefix of the current write key.
- `public_key` (String) Public sources: the key the client ships with.
- `write_key` (String, Sensitive) The secret, returned only at creation (empty after import).

## Import

Import by the source id:

```shell
terraform import bivrotha_source.example <id>
```
