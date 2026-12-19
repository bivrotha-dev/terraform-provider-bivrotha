resource "bivrotha_audience" "buyers" {
  name       = "recent-buyers"
  definition = jsonencode({ version = 2, root = { op = "leaf", predicate = { type = "event", name = "order.placed", where = [], op = "gte", count = 1, window_days = 30 } } })
  purpose    = "analytics"
  usage      = "export"
  k_min      = 50
}

# An exact window: added an item to the cart, and did not buy within an hour of it.
# Windows are in days (window_days, within_days) or exact seconds (window_secs, within_secs).
# Spell out the defaults (where, op, then_absent) so the stored definition matches the plan.
resource "bivrotha_audience" "abandoned_cart" {
  name       = "abandoned-cart-1h"
  definition = jsonencode({ version = 2, root = { op = "leaf", predicate = { type = "sequence", first = "add_to_cart", then = "purchase", then_absent = true, within_secs = 3600, window_days = 30 } } })
  purpose    = "analytics"
  usage      = "first_party"
  k_min      = 1
}
