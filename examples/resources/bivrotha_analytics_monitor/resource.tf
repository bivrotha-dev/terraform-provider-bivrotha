# Alert when more than half of the home slot's answers in the last hour were fallbacks.
resource "bivrotha_analytics_monitor" "home_fallbacks" {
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
resource "bivrotha_analytics_monitor" "shop_stale" {
  name     = "shop catalog stale"
  metric   = "catalog_stale"
  params   = jsonencode({ catalog = "shop", minutes = 60 })
  channels = jsonencode([{ kind = "email", to = "data@example.com" }])
}

# The original monitor: an event dropping to zero or spiking.
resource "bivrotha_analytics_monitor" "purchases" {
  name     = "purchases"
  event    = "purchase"
  channels = jsonencode([{ kind = "email", to = "data@example.com" }])
}
