---
page_title: "bivrotha_preference_topic Resource - bivrotha"
subcategory: ""
description: |-
  A topic the preference centre offers (MK-89). People switch it on or off per channel; a journey send step names it. A required topic is transactional: it ignores a pause and a topic opt-out. Bivrotha sets no defaults: choose each channel yourself.
---

# bivrotha_preference_topic (Resource)

A topic the preference centre offers (MK-89). People switch it on or off per channel; a journey send step names it. A required topic is transactional: it ignores a pause and a topic opt-out. Bivrotha sets no defaults: choose each channel yourself.

API: GET/PUT `/api/v1/preferences/topics` (the API replaces the whole registry in one call; the resource reads, edits and writes it back).

## Example Usage

```terraform
resource "bivrotha_preference_topic" "promotions" {
  key      = "promotions"
  label    = "Promotions and offers"
  defaults = jsonencode({ email = true, sms = false })
}

resource "bivrotha_preference_topic" "orders" {
  key      = "order_updates"
  label    = "Order updates"
  required = true
}
```

## Schema

### Arguments

- `key` (String, Required, forces replacement) Topic key: lower-case letters, digits and underscores, at most 48.
- `label` (String, Required) Name shown to people.
- `description` (String, Optional) What the topic covers.
- `defaults` (String, Optional) JSON object: channel (email, sms, push, in_app, chat) to the value for someone who stated no choice (use jsonencode).
- `required` (Boolean, Optional) Transactional topic (account security, order updates).

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_preference_topic.this '<key>'
```
