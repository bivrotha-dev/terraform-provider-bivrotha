resource "bivrotha_connector_inbound" "partner" {
  connector  = "envelope"
  source_key = "w1"
  unmapped   = "keep"
  inbound = jsonencode({
    "user.password_reset" = { event = "password_reset" }
    "order.created"       = { event = "purchase", identify = true }
  })
}
