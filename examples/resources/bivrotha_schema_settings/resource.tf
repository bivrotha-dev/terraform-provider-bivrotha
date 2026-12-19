resource "bivrotha_schema_settings" "purchase" {
  event_name    = "purchase"
  compatibility = "minor"
  sensitive = jsonencode({
    email = ["support"]
    phone = []
  })
  unique_by = ["order_id"]
}

# fields that describe an item: a listing title with the word "kids" is not held back
resource "bivrotha_schema_settings" "listing_view" {
  event_name = "listing_view"
  subject_matter = jsonencode({
    title         = "item"
    category      = "item"
    "items.brand" = "item"
  })
}
