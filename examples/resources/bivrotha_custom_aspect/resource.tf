resource "bivrotha_custom_aspect" "marketplaces_connected" {
  key            = "x.marketplaces_connected"
  label          = "Marketplaces connected"
  type           = "integer"
  half_life_days = 30
  relations = jsonencode([
    { type = "correlates_with", to = "marketplace_seller.other_sales_channels", weight = 0.6 }
  ])
}

resource "bivrotha_custom_aspect" "seller_tier" {
  key         = "x.seller_tier"
  label       = "Seller tier"
  description = "Which tier of the org's own programme the seller is on."
  type        = "enum"
  values      = ["starter", "growth", "scale"]
  purposes    = ["analytics", "personalization_site"]
}
