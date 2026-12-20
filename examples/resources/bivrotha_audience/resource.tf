resource "bivrotha_audience" "buyers" {
  name       = "recent-buyers"
  definition = jsonencode({ version = 2, root = { op = "leaf", predicate = { type = "event", name = "order.placed", where = [], op = "gte", count = 1, window_days = 30 } } })
  purpose    = "analytics"
  usage      = "export"
  k_min      = 50
}

# An exact window: added an item to the cart, and did not buy within an hour of it.
# Windows are in days (window_days, within_days) or exact seconds (window_secs, within_secs).
resource "bivrotha_audience" "abandoned_cart" {
  name       = "abandoned-cart-1h"
  definition = jsonencode({ version = 2, root = { op = "leaf", predicate = { type = "sequence", first = "add_to_cart", then = "purchase", then_absent = true, within_secs = 3600, window_days = 30 } } })
  purpose    = "analytics"
  usage      = "first_party"
  k_min      = 1
}

# One audience per group (a store, a team): the rules marked group = "$group" count that group's
# events, and each person is a member per group. `parameter` is fixed at creation: changing it
# replaces the audience. Writing "parameter": "group" inside the definition JSON means the same.
resource "bivrotha_audience" "store_savers" {
  name       = "store-savers"
  parameter  = "group"
  definition = jsonencode({ version = 2, root = { op = "leaf", predicate = { type = "event", name = "item_saved", group = "$group", where = [], op = "gte", count = 1, window_days = 30 } } })
  purpose    = "analytics"
  usage      = "first_party"
  k_min      = 5
}

# An audience that reads another (AJ-7): everyone who bought, except the internal and test accounts.
# Put the other audience's id inside jsonencode: the reference is also the order Terraform creates
# them in (the audience that is read first). Audiences may read each other 5 levels deep, never in a loop.
resource "bivrotha_audience" "internal" {
  name       = "internal-and-test"
  definition = jsonencode({ version = 2, root = { op = "leaf", predicate = { type = "trait", path = "account.internal", op = "eq", value = true } } })
  purpose    = "analytics"
  usage      = "first_party"
  k_min      = 1
}

resource "bivrotha_audience" "real_buyers" {
  name = "real-buyers"
  definition = jsonencode({ version = 2, root = { op = "and", children = [
    { op = "leaf", predicate = { type = "event", name = "order.placed", where = [], op = "gte", count = 1, window_days = 90 } },
    { op = "leaf", predicate = { type = "audience", id = bivrotha_audience.internal.id, member = false } },
  ] } })
  purpose = "analytics"
  usage   = "first_party"
  k_min   = 1
}

# A sum, and a sequence tied to the same cart: spent 200 in 90 days; added to a cart and did not
# buy that cart within a day.
resource "bivrotha_audience" "big_spenders" {
  name       = "big-spenders"
  definition = jsonencode({ version = 2, root = { op = "leaf", predicate = { type = "event", name = "order.placed", where = [], agg = "sum", property = "total.amount", op = "gte", value = 200, window_days = 90 } } })
  purpose    = "analytics"
  usage      = "first_party"
  k_min      = 1
}

resource "bivrotha_audience" "abandoned_same_cart" {
  name       = "abandoned-same-cart"
  definition = jsonencode({ version = 2, root = { op = "leaf", predicate = { type = "sequence", steps = [{ name = "add_to_cart" }, { name = "order.placed" }], match_on = ["cart_id"], then_absent = true, within_days = 1, window_days = 7 } } })
  purpose    = "analytics"
  usage      = "first_party"
  k_min      = 1
}
