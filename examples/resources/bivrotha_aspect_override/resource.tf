resource "bivrotha_aspect_override" "age_band" {
  key      = "demographics.age_band"
  label    = "Age group"
  purposes = ["personalisation", "analytics"]
}

resource "bivrotha_aspect_override" "no_income" {
  key      = "finance.income_band"
  disabled = true
}

resource "bivrotha_aspect_override" "item_condition" {
  key            = "marketplace_buyer.preferred_item_condition"
  half_life_days = 30
  extra_values   = ["new_with_tags"]
  value_aliases  = jsonencode({ nwt = "new_with_tags" })
  inferable      = false
}
