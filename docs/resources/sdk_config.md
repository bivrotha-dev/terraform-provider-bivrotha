---
page_title: "bivrotha_sdk_config Resource - bivrotha"
subcategory: ""
description: |-
  The SDK remote config document of one property (WEB-14). Writes to a prod property need `confirm_environment = "prod"` on the provider. Destroy saves an empty document, so SDK defaults apply.
---

# bivrotha_sdk_config (Resource)

The SDK remote config document of one property (WEB-14). Writes to a prod property need `confirm_environment = "prod"` on the provider. Destroy saves an empty document, so SDK defaults apply.

API: GET/PUT `/api/v1/sdk-config?propertyId=`.

## Example Usage

```terraform
resource "bivrotha_sdk_config" "shop" {
  property_id = bivrotha_property.shop.id
  config = jsonencode({
    enabled   = true
    sampling  = { default = 1 }
    denyEvents = ["debug_*"]
    # version guidance per SDK name; the platform's applies to every name not set here
    sdkVersions = {
      "bivrotha-js" = { minSupported = "0.3.0", recommended = "0.4.1", message = "Please update" }
    }
  })
}
```

## Schema

### Arguments

- `property_id` (String, Required, forces replacement)
- `config` (String (JSON), Required)

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_sdk_config.this '<property_id>'
```
