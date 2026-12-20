resource "bivrotha_explain_template" "saved_items" {
  locale = "en"
  code   = "interest_events"
  one    = "You {verb} one {label} piece."
  other  = "You {verb} {count} {label} pieces."
}

resource "bivrotha_explain_template" "popular_es" {
  locale = "es"
  code   = "rec.popular"
  other  = "Lo más popular ahora"
}
