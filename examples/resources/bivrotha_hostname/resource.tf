resource "bivrotha_hostname" "data" {
  hostname    = "data.example.com"
  property_id = bivrotha_property.web.id
}
