resource "bivrotha_alert_channel" "ops" {
  name   = "ops"
  kind   = "email"
  target = "ops@example.com"
}
