resource "bivrotha_event_policy" "shop" {
  property_id = bivrotha_property.shop.id
  schema_mode = "quarantine"
  pii_mode    = "redact"
  session_timeout_seconds = 900
  late_events = jsonencode({
    journeysMaxAgeSeconds     = 3600
    destinationsMaxAgeSeconds = 3600
  })
  rules = jsonencode({
    "*"       = { sampleRate = 1 }
    page_view = { sampleRate = 0.25 }
    search    = { dailyBudget = 50000 }
  })
}
