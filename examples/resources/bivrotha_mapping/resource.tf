resource "bivrotha_mapping" "sneakers" {
  event_name       = "listing_viewed"
  source_path      = "/category"
  taxonomy_node_id = "commerce.fashion.footwear"
  match            = jsonencode({ oneOf = ["sneakers", "boots", "clogs"] })
}

resource "bivrotha_mapping" "any_trading_card" {
  event_name       = "listing_viewed"
  source_path      = "/category"
  taxonomy_node_id = "commerce.collectibles.trading_cards"
  match            = jsonencode({ prefix = "trading card" })
}
