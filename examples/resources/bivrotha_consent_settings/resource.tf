resource "bivrotha_consent_settings" "shop" {
  property_id = bivrotha_property.shop.id
  regions = jsonencode([
    { region = "EU", mode = "opt_in", defaultPurposes = [], honorGpc = true, honorDnt = false, verifyConsentRef = false },
    { region = "US-CA", mode = "opt_out", defaultPurposes = ["analytics"], honorGpc = true, honorDnt = false, verifyConsentRef = false },
  ])
}
