resource "bivrotha_recommend_settings" "this" {
  signal_weights = jsonencode({
    popularity = { offer_made = 10, item_saved = 4 }
    taste      = { item_shared = 2 }
  })
  size_system    = "US"
  half_life_days = 14
}
