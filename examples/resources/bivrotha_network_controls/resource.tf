resource "bivrotha_network_controls" "shop" {
  property_id    = bivrotha_property.shop.id
  blocked_events = ["search"]
  # an event that names no group (groupId) is never shared
  require_group = true
  # hold out 20% of people with no history of their own, to measure network lift
  holdout_pct   = 20
  holdout_scope = "cold_start"
}
