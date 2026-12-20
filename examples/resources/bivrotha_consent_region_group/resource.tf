resource "bivrotha_consent_region_group" "nordics" {
  name        = "NORDICS"
  members     = ["DK", "FI", "NO", "SE"]
  description = "Countries that share one consent policy."
}
