---
page_title: "bivrotha_pull_source Resource - bivrotha"
subcategory: ""
description: |-
  A pull source: a scheduled, cursor-based read of a vendor API (a connector of the catalog that supports it) or of the files under a prefix of a bucket (s3, gcs, azure, r2), queued as events like a webhook or an import.
---

# bivrotha_pull_source (Resource)

A pull source: a scheduled, cursor-based read of a vendor API (a connector of the catalog that supports it) or of the files under a prefix of a bucket (s3, gcs, azure, r2), queued as events like a webhook or an import. A run reads at most 5,000 records or 60 seconds and continues from its cursor next time; an organisation runs one pull at a time. The credential is read-only, sealed server-side and never read back. The kind, connector, property and `since` cannot change; destroying the resource deletes the source and its run history, and keeps the events it queued.

API: POST/GET/PATCH/DELETE `/api/v1/sources/pulls`.

## Example Usage

```terraform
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
```

## Schema

### Arguments

- `property_id` (String, Required, forces replacement) Property the events land in.
- `kind` (String, Required, forces replacement) vendor_api or bucket.
- `connector` (String, Optional, forces replacement) For vendor_api: a connector id of the catalog that supports pulling. Leave unset for a bucket.
- `name` (String, Required) Unique name in the organisation.
- `schedule_minutes` (Number, Required) Minutes between runs, 15-10080.
- `since` (String, Optional, forces replacement) RFC 3339 time: where the first vendor_api run starts reading (some vendors keep only a limited history).
- `secret` (String, Required, Sensitive) The read-only credential: the read-only key or token the connector reads with (its integration page says which), or for a bucket a JSON document with the provider's read-only key.
- `config` (String) Config as a JSON object (jsonencode): a store connector {shop}; a bucket {provider, bucket, prefix, format, mode, mapping, region|accountId|account}.
- `purposes` (List of String, Optional) Purposes the events carry (analytics, personalization, ...).
- `enabled` (Boolean, Optional) false stops the schedule. Default `true`.

### Read-Only

- `id` (String) Resource id: the id of the pull source.
- `status` (String) pending, running, ok or error.
- `next_run_at` (String) When the next run is queued.
- `last_error` (String) Why the last run failed, empty when it did not.

## Import

```shell
terraform import bivrotha_pull_source.this '<pullId>'
```
