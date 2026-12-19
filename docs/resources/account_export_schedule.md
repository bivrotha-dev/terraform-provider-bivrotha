---
page_title: "bivrotha_account_export_schedule Resource - bivrotha"
subcategory: ""
description: |-
  A schedule of account exports: everything the organisation has stored (or its configuration or collected data), one gzip file per table with a checksum and a manifest, written to the bucket of a warehouse connection every interval. With since set, each run starts where the previous one was queued, so the bucket stays up to date. Any change recreates the schedule; destroying it stops the schedule and keeps what was written.
---

# bivrotha_account_export_schedule (Resource)

A schedule of account exports: everything the organisation has stored (or its configuration or collected data), one gzip file per table with a checksum and a manifest, written to the bucket of a warehouse connection every interval. With `since` set, each run starts where the previous one was queued, so the bucket stays up to date. Any change recreates the schedule; destroying it stops the schedule and keeps what was written.

API: POST/GET/DELETE `/api/v1/account/exports`. The files and the format are described in [account export](https://bivrotha.com/docs/account-export).

## Example Usage

```terraform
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
```

## Schema

### Arguments

- `connection_id` (String, Required, forces replacement) Id of an s3, gcs or azure warehouse connection the files are written to.
- `interval_seconds` (Number, Required, forces replacement) Seconds between runs, 3600-2592000.
- `scope` (String, Optional, forces replacement) config, data or all. Default `all`.
- `tables` (List of String, Optional, forces replacement) Tables to export; default every table of the scope. The list is fixed when the schedule is created.
- `since` (String, Optional, forces replacement) RFC 3339 time: the first run exports only rows changed on or after it.
- `prefix` (String, Optional, forces replacement) Path inside the bucket; each run writes to `<prefix>/<exportId>/`.

### Read-Only

- `id` (String) Resource id: the id of the schedule, which is also the id of its first run.
- `next_run_at` (String) When the next run is queued.

## Import

```shell
terraform import bivrotha_account_export_schedule.this '<exportId>'
```
