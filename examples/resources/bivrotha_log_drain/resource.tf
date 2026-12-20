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

# The continuous audit stream: every audit entry in seq order, at least once, as NDJSON with a
# chain_proof line. De-duplicate on the x-bivrotha-stream-seq header.
resource "bivrotha_log_drain" "audit" {
  name   = "siem"
  kind   = "https"
  stream = "audit"
  config = jsonencode({ url = "https://siem.example.com/bivrotha-audit" })
  secrets = jsonencode({ token = var.siem_token })
}
