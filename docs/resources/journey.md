---
page_title: "bivrotha_journey Resource - bivrotha"
subcategory: ""
description: |-
  A journey. A changed definition publishes the next immutable version. Journeys cannot be deleted, so destroy pauses the journey and shows a warning.
---

# bivrotha_journey (Resource)

A journey. A changed definition publishes the next immutable version. Journeys cannot be deleted, so destroy pauses the journey and shows a warning.

API: GET/POST `/api/v1/journeys`, POST `/api/v1/journeys/{id}`.

## Example Usage

```terraform
resource "bivrotha_journey" "welcome" {
  name       = "welcome"
  status     = "live"
  definition = jsonencode({ trigger = "signup", steps = [] })
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement)
- `status` (String, Optional) `draft`, `live` or `paused`.
- `definition` (String, Optional) JSON, use `jsonencode`.

The `definition` accepts the journey fields added for sending:

- A send step's `data`: a map of keys to values, references (`{"ref": "attributes.plan"}`) or `{"recommend": ...}` lists, resolved when the send is made and carried to the message.
- A send step's `priority` and `expires_secs` for in-app messages.
- A wait step's `of_step`: the name of a send step; the wait is released only by a delivery result (opened, clicked) of that step's own send.
- A wait step's `max_hold_secs`: how long a held send waits for a quiet window before it goes out.
- A journey's `throttle`: at most `max` sends per window across the journey, the rest wait for the next window.

Their exact names and limits are in the API reference of `POST /journeys`.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_journey.this '<journey id>'
```
