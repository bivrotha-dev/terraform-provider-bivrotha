resource "bivrotha_source" "web" {
  name        = "website"
  property_id = bivrotha_property.web.id
  tags        = ["web", "prod"]
}

output "write_key" {
  value     = bivrotha_source.web.write_key
  sensitive = true
}

# One public key per shipped client: a leaked key or a broken build is switched off alone.
resource "bivrotha_source" "ios" {
  name        = "ios"
  kind        = "public"
  property_id = bivrotha_property.web.id
  app_ids     = ["com.example.app"]
}

resource "bivrotha_source" "extension" {
  name            = "extension"
  kind            = "public"
  property_id     = bivrotha_property.web.id
  allowed_origins = ["chrome-extension://abcdefghijklmnopabcdefghijklmnop"]
}

# One system, narrowed: it may send three kinds of event, from one network, at most 50 requests a second.
resource "bivrotha_source" "billing" {
  name            = "billing"
  property_id     = bivrotha_property.web.id
  allowed_events  = ["invoice_paid", "invoice_failed", "refund_*"]
  allowed_ips     = ["203.0.113.0/24"]
  rate_per_second = 50
  schema_mode     = "reject"
}
