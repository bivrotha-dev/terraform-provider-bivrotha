resource "bivrotha_audience" "buyers" {
  name       = "recent-buyers"
  definition = jsonencode({ event = "order.placed", within_days = 30 })
  purpose    = "analytics"
  k_min      = 50
}
