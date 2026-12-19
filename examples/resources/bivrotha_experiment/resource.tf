resource "bivrotha_experiment" "checkout" {
  property_id    = bivrotha_property.shop.id
  flag_key       = bivrotha_flag.checkout.key
  name           = "One-page checkout"
  primary_metric = "purchase"
  hypothesis     = "A shorter checkout converts more visitors."
  guardrails = jsonencode([
    { event = "refund", max_drop_pct = 5 },
    { metric = { event = "refund_requested", kind = "count" }, direction = "rise", max_change_pct = 10 },
  ])
  secondary_metrics = jsonencode([{ event = "page_view", kind = "count" }])
  analysis          = "sequential"
}
