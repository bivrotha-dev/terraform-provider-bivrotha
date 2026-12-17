resource "bivrotha_identity_rules" "this" {
  priority = ["account_id", "contact_token", "network_handoff", "property_id"]
  limits   = jsonencode({ contact_token = 5 })
}
