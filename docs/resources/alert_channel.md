---
page_title: "bivrotha_alert_channel Resource - bivrotha"
subcategory: ""
description: |-
  An alert channel (OP-85): where a monitor's alerts go, an email address or an https webhook. The target is write-only (a webhook URL carries its own token): it is kept from the configuration, never read back, and a change recreates the channel.
---

# bivrotha_alert_channel (Resource)

An alert channel (OP-85): where a monitor's alerts go, an email address or an https webhook. The target is write-only (a webhook URL carries its own token): it is kept from the configuration, never read back, and a change recreates the channel.

API: GET/POST/DELETE `/api/v1/observability/channels`, PATCH `/api/v1/labels/alert-channels/{id}`.

## Example Usage

```terraform
resource "bivrotha_alert_channel" "ops" {
  name   = "ops"
  kind   = "email"
  target = "ops@example.com"
}
```

## Schema

### Arguments

- `kind` (String, Required, forces replacement) `email` or `webhook`.
- `target` (String, Required, Sensitive, forces replacement) The email address, or the public https webhook URL.
- `name` (String, Optional) Name the channel is listed by; unset = `<kind>:<8 hex of sha256(target)>`.

### Read-Only

- `id` (String) Resource id.


## Import

```shell
terraform import bivrotha_alert_channel.this '<channel id>'
```
