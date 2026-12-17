resource "bivrotha_sdk_config" "shop" {
  property_id = bivrotha_property.shop.id
  config = jsonencode({
    enabled   = true
    sampling  = { default = 1 }
    denyEvents = ["debug_*"]
  })
}
