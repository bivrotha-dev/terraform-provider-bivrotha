# Deprecated alias of bivrotha_monitor.
resource "bivrotha_analytics_monitor" "purchases" {
  name     = "purchases"
  event    = "purchase"
  channels = jsonencode([{ kind = "email", to = "data@example.com" }])
}
