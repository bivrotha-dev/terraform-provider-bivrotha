resource "bivrotha_hostname" "data" {
  hostname    = "data.example.com"
  property_id = bivrotha_property.web.id
}

# the preference centre and the rights portal on your own domain (white-label pages)
resource "bivrotha_hostname" "privacy" {
  hostname = "privacy.example.com"
  purpose  = "pages"
}
