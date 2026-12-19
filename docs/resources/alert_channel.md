---
page_title: "bivrotha_alert_channel Resource - bivrotha"
subcategory: ""
description: |-
  An alert channel (OP-78): where alerts are sent, and which alerts it receives.
---

# bivrotha_alert_channel (Resource)

An alert channel (OP-78): where alerts are sent, an email address or a webhook URL of any chat, observability or paging tool (its payload shape is picked from the host), and which alerts it receives. `filter` limits it by property, environment, alert kind and minimum severity; without it the channel gets every alert. A filter that is too narrow silently drops alerts: test it with `bivrotha alerts channels test`. The target of a webhook carries its token, so it is sensitive.

API: GET/POST/PATCH/DELETE `/api/v1/observability/channels`.

## Example Usage

```terraform
# Page only for critical alerts of production properties.
resource "bivrotha_alert_channel" "oncall" {
  kind   = "webhook"
  name   = "on-call"
  target = "https://events.example.com/v2/enqueue?routing_key=REPLACE"
  filter = jsonencode({
    environments = ["prod"]
    minSeverity  = "critical"
  })
}

# Billing alerts go to the finance mailbox only.
resource "bivrotha_alert_channel" "finance" {
  kind   = "email"
  target = "finance@example.com"
  filter = jsonencode({ kinds = ["quota_warning", "quota_critical", "quota_exceeded"] })
}
```

## Schema

### Arguments

- `kind` (String, Required) `email` or `webhook`. Changing it creates a new channel.
- `target` (String, Required, Sensitive) An email address, or a public https webhook URL without credentials.
- `name` (String, Optional) A label for the channel (up to 120 characters).
- `filter` (String, Optional) JSON (use `jsonencode`) `{propertyIds, environments, kinds, minSeverity}`: which alerts the channel receives. An absent key matches everything.
- `active` (Boolean, Optional) `false` keeps the channel but sends it nothing. Default true.

### Read-Only

- `id` (String) Resource id.
- `signing_secret` (String, Sensitive) Webhook channels, when the operator enables signing: the secret the deliveries are signed with.

## Import

```shell
terraform import bivrotha_alert_channel.this '<channelId>'
```
