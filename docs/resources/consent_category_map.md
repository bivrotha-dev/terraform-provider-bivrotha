---
page_title: "bivrotha_consent_category_map Resource - bivrotha"
subcategory: ""
description: |-
  The category map of one property (CS-25): a consent platform's own category names to the purposes or consent scopes they stand for. Destroy removes it. `bivrotha_consent_settings` carries regions only and does not carry the map; this resource does. Sensitive under an approval policy: set the provider's `approval_id` to an approved request (or use `bivrotha apply`).
---

# bivrotha_consent_category_map (Resource)

The category map of one property (CS-25): a consent platform's own category names to the purposes or consent scopes they stand for. Destroy removes it. `bivrotha_consent_settings` carries regions only and does not carry the map; this resource does. Sensitive under an approval policy: set the provider's `approval_id` to an approved request (or use `bivrotha apply`).

API: GET/PUT `/api/v1/consent/settings` (`categoryMap`).

## Example Usage

```terraform
resource "bivrotha_consent_category_map" "shop" {
  property_id = bivrotha_property.shop.id
  category_map = jsonencode({
    statistics  = ["analytics", "measurement"]
    preferences = ["personalization_site"]
    marketing   = ["advertising"]
    functional  = ["personalization_site"]
    necessary   = []
  })
}
```

## Schema

### Arguments

- `property_id` (String, Required, forces replacement)
- `category_map` (String (JSON), Required. Category name to a list of purposes or consent scopes; `[]` = strictly necessary. At most 64 categories of at most 8 targets; `security` is refused.)

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_consent_category_map.this '<property_id>'
```
