resource "bivrotha_log_drain" "requests" {
  name   = "request-log"
  kind   = "https"
  stream = "requests"
  config = jsonencode({ url = "https://logs.example.com/ingest" })
  secrets = jsonencode({ token = var.log_intake_token })
}

# Verify deliveries with the signing secret: HMAC-SHA256 of "<t>.<body>" in X-Bivrotha-Signature.
output "request_log_signing_secret" {
  value     = bivrotha_log_drain.requests.signing_secret
  sensitive = true
}
