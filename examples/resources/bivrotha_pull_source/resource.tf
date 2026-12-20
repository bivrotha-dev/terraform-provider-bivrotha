# Read a vendor's recent history every hour with a restricted, read-only key. Events a webhook
# already delivered are the same events, so nothing is counted twice.
resource "bivrotha_pull_source" "vendor" {
  property_id      = bivrotha_property.shop.id
  kind             = "vendor_api"
  connector        = "acme"
  name             = "acme-history"
  schedule_minutes = 60
  since            = "2026-12-01T00:00:00Z"
  secret           = var.vendor_read_key
  purposes         = ["analytics"]
}

# Read new ndjson files from a bucket every 15 minutes, as events.
resource "bivrotha_pull_source" "events_bucket" {
  property_id      = bivrotha_property.shop.id
  kind             = "bucket"
  name             = "partner-events"
  schedule_minutes = 15
  secret           = jsonencode({ accessKey = var.bucket_access_key, secretKey = var.bucket_secret_key })
  config = jsonencode({
    provider = "s3"
    bucket   = "partner-drops"
    prefix   = "events/"
    region   = "eu-west-1"
    format   = "ndjson"
    mode     = "events"
  })
}
