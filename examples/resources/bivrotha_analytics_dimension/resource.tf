# Keep the item category of listing_created events as a dimension; other dimensions of the org stay.
resource "bivrotha_analytics_dimension" "category" {
  event = "listing_created"
  path  = "item.category"
}
