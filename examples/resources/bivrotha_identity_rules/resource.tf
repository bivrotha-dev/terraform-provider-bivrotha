resource "bivrotha_identity_rules" "this" {
  priority = ["account_id", "contact_token", "network_handoff", "property_id"]
  limits   = jsonencode({ contact_token = 5 })

  # anonymous events from a device that carried several accounts count half (1 = off)
  shared_device_weight = 0.5
}
