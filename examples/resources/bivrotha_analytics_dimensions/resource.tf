# Keep the item category of listings and the plan of every event as dimensions.
resource "bivrotha_analytics_dimensions" "this" {
  dimensions = jsonencode([
    { event = "listing_created", path = "item.category" },
    { path = "plan" },
  ])
}
