---
page_title: "bivrotha_property_app_clients Resource - bivrotha"
subcategory: ""
description: |-
  The native apps of a property and what a public-key call with no Origin must prove. Destroy sets the mode back to open and removes the apps.
---

# bivrotha_property_app_clients (Resource)

The native apps of a property and what a public-key call with no `Origin` must prove. `app_write_mode` is `open` (nothing), `visitor_token` (every write carries a visitor token minted for its anonymous id; the default) or `attested` (every call carries an app token issued after the platform attested the install). `app_clients` is the whole list of apps. Destroy sets the mode back to `open` and removes the apps. A prod property needs the environment confirmed: set `confirm_environment = "prod"` on the provider.

API: GET/PUT `/api/v1/properties/{id}/app-clients`.

## Example Usage

```terraform
resource "bivrotha_property_app_clients" "apps" {
  property_id    = bivrotha_property.app.id
  app_write_mode = "attested"
  app_clients = jsonencode([
    {
      platform    = "ios"
      appId       = "com.example.app"
      attestation = { provider = "ios_attest", teamId = "ABCDE12345" }
    },
    { platform = "android", appId = "com.example.app" },
  ])
}
```

## Schema

### Arguments

- `property_id` (String, Required, forces replacement) Property id.
- `app_write_mode` (String, Optional) `open`, `visitor_token` (default) or `attested`.
- `app_clients` (String, Optional, Sensitive) JSON list (use `jsonencode`) of `{platform: ios|android|other, appId, attestation?: {provider: ios_attest|android_integrity, teamId?, credential?}}`. A credential (the android service account key) is sealed by the API and never read back, so it is not compared; leave it out to keep the stored one.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_property_app_clients.this '<property_id>'
```
