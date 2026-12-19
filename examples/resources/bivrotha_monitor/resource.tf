# Alert when the backend source has sent nothing for 10 minutes.
resource "bivrotha_monitor" "backend_silent" {
  name           = "backend stopped"
  source_id      = bivrotha_source.backend.id
  rule           = "silent"
  silent_minutes = 10
  channels = jsonencode([
    { kind = "email", to = "oncall@example.com" },
    { kind = "webhook", url = "https://chat.example.com/incoming/T000" },
  ])
}

# A source that sends a few times a day: only check from 8 to 18 UTC.
resource "bivrotha_monitor" "nightly_job" {
  name           = "nightly export source"
  source_id      = bivrotha_source.exports.id
  rule           = "silent"
  silent_minutes = 1440
  active_hours   = jsonencode({ fromHour = 8, toHour = 18 })
  channels       = jsonencode([{ kind = "email", to = "data@example.com" }])
}

# Orders drop to zero or double within 15 minutes.
resource "bivrotha_monitor" "orders" {
  name           = "orders volume"
  event          = "order_completed"
  rule           = "both"
  window_minutes = 15
  channels       = jsonencode([{ kind = "email", to = "oncall@example.com" }])
}

# Alert when more than half of the home slot's answers in the last hour were fallbacks.
resource "bivrotha_monitor" "home_fallbacks" {
  name   = "home fallback share"
  metric = "rec_fallback_share"
  params = jsonencode({
    slot        = "home"
    threshold   = 0.5
    windowHours = 1
    minAnswers  = 100
  })
  channels = jsonencode([{ kind = "webhook", url = "https://hooks.example.com/bivrotha" }])
}

# Alert when the shop catalog has had no write for an hour.
resource "bivrotha_monitor" "shop_stale" {
  name     = "shop catalog stale"
  metric   = "catalog_stale"
  params   = jsonencode({ catalog = "shop", minutes = 60 })
  channels = jsonencode([{ kind = "email", to = "data@example.com" }])
}

# The original monitor: an event dropping to zero or spiking.
resource "bivrotha_monitor" "purchases" {
  name     = "purchases"
  event    = "purchase"
  channels = jsonencode([{ kind = "email", to = "data@example.com" }])
}
