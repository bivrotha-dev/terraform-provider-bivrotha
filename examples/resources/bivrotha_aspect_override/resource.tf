resource "bivrotha_aspect_override" "age_band" {
  key      = "demographics.age_band"
  label    = "Age group"
  purposes = ["personalisation", "analytics"]
}

resource "bivrotha_aspect_override" "no_income" {
  key      = "finance.income_band"
  disabled = true
}
