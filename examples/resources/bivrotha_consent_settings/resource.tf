resource "bivrotha_consent_settings" "shop" {
  property_id = bivrotha_property.shop.id
  regions = jsonencode([
    { region = "EU", mode = "opt_in", defaultPurposes = [], honorGpc = true, honorDnt = false, verifyConsentRef = false },
    { region = "US-CA", mode = "opt_out", defaultPurposes = ["analytics"], honorGpc = true, honorDnt = false, verifyConsentRef = false },
    # what GPC and DNT remove is per row; leave the keys out for the built-in three (advertising, clean_room, research)
    { region = "DE", mode = "opt_in", defaultPurposes = [], honorGpc = true, honorDnt = true, dntRemoves = ["analytics"], verifyConsentRef = false },
  ])
  cmp_withdrawal = "revoke"       # or "erase": a full withdrawal also erases the person
  on_revoke      = "strip_purpose" # or "keep", "delete_if_no_purpose_left"
}
