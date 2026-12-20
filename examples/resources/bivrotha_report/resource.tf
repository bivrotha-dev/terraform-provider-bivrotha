resource "bivrotha_report" "weekly_sales" {
  name       = "Weekly sales"
  definition = jsonencode({ metric = "events", event = "order_completed", window_days = 7 })
}
