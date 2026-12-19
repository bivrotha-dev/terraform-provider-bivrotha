resource "bivrotha_interest_alias" "nike" {
  kind      = "brand"
  canonical = "nike"
  aliases   = ["nike sb", "nike inc"]
}

resource "bivrotha_interest_alias" "sneakers" {
  kind      = "category"
  canonical = "shoes"
  aliases   = ["footwear", "sneakers"]
}
