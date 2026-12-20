---
page_title: "bivrotha_audience_destination Resource - bivrotha"
subcategory: ""
description: |-
  An audience attached to a destination that takes membership, with its sync state.
---

# bivrotha_audience_destination (Resource)

An audience attached to a destination that takes membership: an existing destination (`destination_id`, with the attachment's own settings in `config`: a list id, an audience id) or a new signed webhook (`url`). A destination with at least one attachment receives audience events only through its attachments. Destroy removes the attachment, not the destination (a webhook destination created by `url` is removed with its last attachment). Set exactly one of `destination_id` and `url`; the destination's catalog entry must be membership-capable (`membership` in the catalog). `enabled = false` pauses the attachment in place; every other change replaces it.

API: GET/POST/PATCH/DELETE `/api/v1/destinations/{id}/bindings` (an existing destination), POST/DELETE `/api/v1/audiences/{id}/destinations` (a webhook).

## Example Usage

```terraform
resource "bivrotha_audience_destination" "newsletter" {
  destination_id = bivrotha_destination.mailer.id
  audience_id    = bivrotha_audience.subscribers.id
  config         = jsonencode({ list_id = "123" })
  events         = ["audience_entered", "audience_exited"]
}

# a signed webhook for one audience; the secret is known after create
resource "bivrotha_audience_destination" "relay" {
  audience_id = bivrotha_audience.subscribers.id
  url         = "https://hooks.example.com/audiences"
  events      = ["audience_entered", "audience_exited"]
}
```

## Schema

### Arguments

- `audience_id` (String, Required) Id of the audience.
- `destination_id` (String, Optional) Id of an existing destination that takes membership. Omit when `url` is set.
- `url` (String, Optional) An https endpoint: creates a signed webhook destination for the audience. Omit when `destination_id` is set.
- `config` (String, Optional, Sensitive) JSON object (use `jsonencode`) with the driver's binding fields, e.g. `{"list_id":"123"}`. Kept from the configuration: the API returns digests only.
- `events` (Set of String, Optional) `audience_entered` and/or `audience_exited`; unset = both.
- `sync` (Boolean, Optional) Send the audience's current members when the attachment is created. Default true.
- `enabled` (Boolean, Optional) false pauses the attachment: nothing is queued through it and no sync runs. Default true.

### Read-Only

- `id` (String) Resource id.
- `state` (String) Sync state: pending, syncing, in_sync, degraded or disabled.
- `secret` (String, Sensitive) The signing secret of a webhook created by `url`; known only after create (never returned again).

## Import

```shell
terraform import bivrotha_audience_destination.example '<destinationId>/<bindingId>'
```
