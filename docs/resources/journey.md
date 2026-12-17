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

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_journey.this '<journey id>'
```
