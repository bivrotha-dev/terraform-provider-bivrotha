# Native apps send no Origin header: they prove where their writes come from with a visitor token.
resource "bivrotha_property_write_proof" "app" {
  property_id          = bivrotha_property.app.id
  write_proof          = "visitor_token"
  pixel_without_origin = false
}
