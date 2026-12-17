resource "bivrotha_handoff" "shop" {
  property_id = bivrotha_property.shop.id
  enabled     = true
}
