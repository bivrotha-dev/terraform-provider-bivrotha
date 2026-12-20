# Keep a restricted domain for security and analytics (the standard setting needs no resource).
# Open it to personalisation as its controller: list personalization_site and set personalization.
resource "bivrotha_aspect_domain_override" "risk_fraud" {
  domain          = "risk_fraud"
  purposes        = ["security", "analytics", "personalization_site"]
  personalization = true
}

# Switch a whole domain off for this org.
resource "bivrotha_aspect_domain_override" "no_astrology" {
  domain   = "astrology_spirituality"
  disabled = true
}
