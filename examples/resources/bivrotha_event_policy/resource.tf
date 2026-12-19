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

  # the PII guard (EV-65, EV-66)
  pii_kinds = jsonencode({ secret = "redact", email = "flag" })
  pii_rules = jsonencode([
    { name = "order_ref", pattern = "ORD-[0-9]{8}", action = "flag" },
  ])
  pii_allow        = ["attributes.support_email"]
  url_strip_params = ["token", "code", "sid"]
  pii_subject_ids  = "block"
}
