resource "bivrotha_dashboard" "growth" {
  name       = "Growth"
  report_ids = [bivrotha_report.weekly_sales.id]
}
