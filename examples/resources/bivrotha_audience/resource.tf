resource "bivrotha_audience" "buyers" {
  name       = "recent-buyers"
  definition = jsonencode({ version = 2, root = { op = "leaf", predicate = { type = "event", name = "order.placed", where = [], op = "gte", count = 1, window_days = 30 } } })
  purpose    = "analytics"
  usage      = "export"
  k_min      = 50
}
