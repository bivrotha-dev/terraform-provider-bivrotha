# Days, weeks and months in analytics start at New York midnight; weeks start on Sunday.
resource "bivrotha_analytics_settings" "this" {
  tz         = "America/New_York"
  week_start = "sunday"
}
