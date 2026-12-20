---
page_title: "bivrotha_hostname Resource - bivrotha"
subcategory: ""
description: |-
  A custom hostname (EDGE-10): your own subdomain pointed at the edge, with a certificate the provider issues. Any change recreates it, which issues a new certificate; point the CNAME again if the target changed.
---

# bivrotha_hostname (Resource)

A custom hostname (EDGE-10): your own subdomain pointed at the edge, with a certificate the provider issues. Any change recreates it, which issues a new certificate; point the CNAME again if the target changed.

API: GET/POST/DELETE `/api/v1/hostnames`.

## Example Usage

```terraform
resource "bivrotha_hostname" "data" {
  hostname    = "data.example.com"
  property_id = bivrotha_property.web.id
}
```

## Schema

### Arguments

- `hostname` (String, Required, forces replacement) The hostname, e.g. `data.example.com`.
- `property_id` (String, Optional, forces replacement) Property the hostname serves; unset = the org.
- `region` (String, Optional, forces replacement) Region the traffic is served from.
- `purpose` (String, Optional, forces replacement) What the hostname is for: `edge` (or `collection`, the default) serves first-party collection on the edge, `pages` serves the preference centre at `/` and the rights portal at `/rights` in the org's branding (a verified organization; one on Free and Growth), `preference_centre` serves the preference centre only.

### Read-Only

- `id` (String) Resource id.
- `status` (String, Read-only) Verification and certificate status, from the provider.

## Import

```shell
terraform import bivrotha_hostname.this '<hostname>'
```
