resource "bivrotha_consent_category_map" "shop" {
  property_id = bivrotha_property.shop.id
  category_map = jsonencode({
    statistics  = ["analytics", "measurement"]
    preferences = ["personalization_site"]
    marketing   = ["advertising"]
    functional  = ["personalization_site"]
    necessary   = []
  })
}
