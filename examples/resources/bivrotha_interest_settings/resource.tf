resource "bivrotha_interest_settings" "this" {
  event_weights = jsonencode({
    item_viewed = 1
    item_saved  = 3
    offer_made  = 5
    purchase    = 8
  })
  half_life_days = jsonencode({ brand = 120, category = 60, era = 365 })
  after_purchase = jsonencode([
    { node = "private/category/coat", mode = "satisfied", days = 30 },
    { node = "private/category/trading-cards", mode = "boost", boost = 2 },
  ])
  interest_attributes = jsonencode([
    { attribute = "category" },
    { attribute = "brand" },
    { attribute = "era" },
    { attribute = "price", bands = [25, 75] },
  ])
}
