---
page_title: "bivrotha_webhook Resource - bivrotha"
subcategory: ""
description: |-
  A management-event webhook (API-9): an https endpoint subscribed to events such as config.*. The signing secret is returned once, on create, and kept in state (sensitive); rotate it by recreating the webhook. Config lock (DX-68) applies to a webhook of the file's.
---

# bivrotha_webhook (Resource)

A management-event webhook (API-9): an https endpoint subscribed to events such as config.*. The signing secret is returned once, on create, and kept in state (sensitive); rotate it by recreating the webhook. Config lock (DX-68) applies to a webhook of the file's.

API: GET/POST/PATCH/DELETE `/api/v1/webhooks`.

## Example Usage

```terraform
resource "bivrotha_webhook" "config_changes" {
  url         = "https://hooks.example.com/bivrotha"
  events      = ["config.*"]
  description = "Config changes to the audit channel"
}
```

## Schema

### Arguments

- `url` (String, Required, forces replacement) The https endpoint. Changing it recreates the webhook.
- `events` (List of strings, Required) Event patterns to deliver, e.g. `config.*` or `*`.
- `description` (String, Optional) Free text.
- `enabled` (Boolean, Optional) Delivery on or off. Default true.

### Read-Only

- `id` (String) Resource id.
- `secret` (String, Read-only, Sensitive) Signing secret, shown once at create.

## Import

```shell
terraform import bivrotha_webhook.this '<webhook id>'
```
