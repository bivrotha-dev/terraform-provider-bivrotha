resource "bivrotha_webhook" "config_changes" {
  url         = "https://hooks.example.com/bivrotha"
  events      = ["config.*"]
  description = "Config changes to the audit channel"
}
