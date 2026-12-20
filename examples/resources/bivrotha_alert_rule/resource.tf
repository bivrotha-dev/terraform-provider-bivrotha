# A property that averages 20 events an hour is too small for the default (100): alert when it stops.
resource "bivrotha_alert_rule" "small_site_silent" {
  kind        = "volume_zero"
  property_id = bivrotha_property.shop.id
  threshold   = 10
}

# Org-wide: send a still-firing destination failure again every 30 minutes.
resource "bivrotha_alert_rule" "destinations_renotify" {
  kind             = "destination_failures"
  renotify_minutes = 30
}
