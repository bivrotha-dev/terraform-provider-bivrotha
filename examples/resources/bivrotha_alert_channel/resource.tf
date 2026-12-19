# Page only for critical alerts of production properties.
resource "bivrotha_alert_channel" "oncall" {
  kind   = "webhook"
  name   = "on-call"
  target = "https://events.example.com/v2/enqueue?routing_key=REPLACE"
  filter = jsonencode({
    environments = ["prod"]
    minSeverity  = "critical"
  })
}

# Billing alerts go to the finance mailbox only.
resource "bivrotha_alert_channel" "finance" {
  kind   = "email"
  target = "finance@example.com"
  filter = jsonencode({ kinds = ["quota_warning", "quota_critical", "quota_exceeded"] })
}
