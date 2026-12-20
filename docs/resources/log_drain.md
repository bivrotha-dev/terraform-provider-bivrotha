---
page_title: "bivrotha_log_drain Resource - bivrotha"
subcategory: ""
description: |-
  A log drain: ships the requests, deliveries, alerts or audit stream to an HTTPS intake (NDJSON batches signed with X-Bivrotha-Signature) or an S3-compatible bucket (gzip NDJSON objects). Secrets are sealed server-side and never read back. A drain that fails 50 batches in a row is switched off and raises the alert drain_disabled; setting enabled to true again switches it back on. With stream = "audit" the drain is the continuous audit stream: every audit entry in order, at least once, with the hash chain proof (an audit stream is retried for 24 hours before it is switched off; creating one needs audit.read and org.manage). Replay it from a seq with POST /log-drains/{id}/replay.
---

# bivrotha_log_drain (Resource)

A log drain: ships the requests, deliveries, alerts or audit stream to an HTTPS intake (NDJSON batches signed with X-Bivrotha-Signature) or an S3-compatible bucket (gzip NDJSON objects). Secrets are sealed server-side and never read back. A drain that fails 50 batches in a row is switched off and raises the alert drain_disabled; setting enabled to true again switches it back on. With stream = "audit" the drain is the continuous audit stream: every audit entry in order, at least once, with the hash chain proof (an audit stream is retried for 24 hours before it is switched off; creating one needs audit.read and org.manage). Replay it from a seq with POST /log-drains/{id}/replay.

API: GET/POST `/api/v1/log-drains`, PATCH/DELETE `/api/v1/log-drains/{id}`.

## Example Usage

```terraform
resource "bivrotha_log_drain" "requests" {
  name   = "request-log"
  kind   = "https"
  stream = "requests"
  config = jsonencode({ url = "https://logs.example.com/ingest" })
  secrets = jsonencode({ token = var.log_intake_token })
}

# Verify deliveries with the signing secret: HMAC-SHA256 of "<t>.<body>" in X-Bivrotha-Signature.
output "request_log_signing_secret" {
  value     = bivrotha_log_drain.requests.signing_secret
  sensitive = true
}

# The continuous audit stream: every audit entry in seq order, at least once, as NDJSON with a
# chain_proof line. De-duplicate on the x-bivrotha-stream-seq header.
resource "bivrotha_log_drain" "audit" {
  name   = "siem"
  kind   = "https"
  stream = "audit"
  config = jsonencode({ url = "https://siem.example.com/bivrotha-audit" })
  secrets = jsonencode({ token = var.siem_token })
}
```

## Schema

### Arguments

- `name` (String, Required) Drain name, unique in the organisation.
- `kind` (String, Required, forces replacement) https or object_storage.
- `stream` (String, Required, forces replacement) requests, deliveries, alerts or audit.
- `config` (String (JSON), Required) Non-secret settings as a JSON object. https: `{"url": "https://…", "authHeader": "Authorization"}`. object_storage: `{"endpoint": "https://…", "bucket": "…", "region": "…", "prefix": "…"}`.
- `secrets` (String (JSON), Optional, Sensitive, write-only) Secret values as a JSON object of strings. https: `{"token": "…"}`. object_storage: `{"accessKeyId": "…", "secretAccessKey": "…"}`.
- `enabled` (Boolean, Optional, defaults to true) False pauses the drain; true switches a drain that was switched off back on.

### Read-Only

- `id` (String) Resource id.
- `signing_secret` (String, Sensitive) https drains: the secret to verify X-Bivrotha-Signature with.

## Import

```shell
terraform import bivrotha_log_drain.this '<drain_id>'
```
