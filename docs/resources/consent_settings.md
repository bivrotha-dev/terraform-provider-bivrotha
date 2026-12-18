---
page_title: "bivrotha_consent_settings Resource - bivrotha"
subcategory: ""
description: |-
  Consent jurisdiction defaults of one property (CON-2, CON-12): its whole region set. Destroy clears the property's overrides so the org-wide rows apply. Sensitive under an approval policy: set the provider's `approval_id` to an approved request (or use `bivrotha apply`).
---

# bivrotha_consent_settings (Resource)

Consent jurisdiction defaults of one property (CON-2, CON-12): its whole region set. Destroy clears the property's overrides so the org-wide rows apply. Sensitive under an approval policy: set the provider's `approval_id` to an approved request (or use `bivrotha apply`).

API: GET/PUT `/api/v1/consent/settings`.

## Example Usage

```terraform
resource "bivrotha_consent_settings" "shop" {
  property_id = bivrotha_property.shop.id
  regions = jsonencode([
    { region = "EU", mode = "opt_in", defaultPurposes = [], honorGpc = true, honorDnt = false, verifyConsentRef = false },
    { region = "US-CA", mode = "opt_out", defaultPurposes = ["analytics"], honorGpc = true, honorDnt = false, verifyConsentRef = false },
  ])
}
```

## Schema

### Arguments

- `property_id` (String, Required, forces replacement)
- `regions` (String (JSON), Required. Give every field of each region so it reads back equal.)

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_consent_settings.this '<property_id>'
```
