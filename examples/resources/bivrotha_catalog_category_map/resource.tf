resource "bivrotha_catalog_category_map" "pokemon" {
  category = "Trading Cards > Pokemon"
  nodes    = jsonencode({ "commerce.collectibles.trading_cards.collectible_card_games" = 1 })
}
