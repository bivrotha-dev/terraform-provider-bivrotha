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
