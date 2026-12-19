resource "bivrotha_network_controls" "shop" {
  property_id    = bivrotha_property.shop.id
  blocked_events = ["search"]
  # an event that names no group (groupId) is never shared
  require_group = true
}
