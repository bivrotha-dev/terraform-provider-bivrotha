resource "bivrotha_retention_policy" "eu_analytics" {
  purpose = "analytics"
  region  = "EU"
  days    = 90
}
