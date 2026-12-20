# This org pays through another org (its parent in an org group), and may use at most 1,000
# accepted events a month of the pool it shares.
resource "bivrotha_billing_identity" "this" {
  billing_org_id = "0b9f3c1e-5d2a-4a57-9a43-1c6f0e8d7b21"
  quota_caps     = jsonencode({ accepted_events = 1000 })
}
