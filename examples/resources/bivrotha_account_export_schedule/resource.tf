# A backup of the whole organisation to your own bucket every day, kept up to date: the first
# run exports everything, each next run only what changed since the previous one was queued.
resource "bivrotha_account_export_schedule" "nightly" {
  connection_id    = bivrotha_warehouse_connection.backups.id
  prefix           = "bivrotha/nightly"
  scope            = "all"
  since            = "2026-12-01T00:00:00Z"
  interval_seconds = 86400
}

# Only the configuration, once a week.
resource "bivrotha_account_export_schedule" "config" {
  connection_id    = bivrotha_warehouse_connection.backups.id
  prefix           = "bivrotha/config"
  scope            = "config"
  interval_seconds = 604800
}
