---
page_title: "bivrotha_journey Resource - bivrotha"
subcategory: ""
description: |-
  A journey. A changed definition publishes the next immutable version. Journeys cannot be deleted, so destroy pauses the journey and shows a warning.
---

# bivrotha_journey (Resource)

A journey. A changed definition publishes the next immutable version. Journeys cannot be deleted, so destroy pauses the journey and shows a warning.

API: GET/POST `/api/v1/journeys` (read with `case=camel`), POST `/api/v1/journeys/{id}/publish` for a definition and POST `/api/v1/journeys/{id}/status` for a status.

The definition can be written in camelCase (canonical: `reentrySecs`, `quietHours.startHour`) or snake_case (accepted until 2027-12-31); the provider compares both spellings as equal, so changing the spelling alone plans nothing and publishes no version.

## Example Usage

```terraform
resource "bivrotha_journey" "welcome" {
  name       = "welcome"
  status     = "live"
  definition = jsonencode({
    entry = { type = "event", name = "signup" }
    start = "done"
    steps = { done = { type = "exit" } }
  })
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement)
- `status` (String, Optional) `draft`, `live` or `paused`.
- `definition` (String, Optional) JSON, use `jsonencode`. At most 200 steps and waits of up to 366 days; see the journey limits in `GET /api/v1/limits`.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_journey.this '<journey id>'
```
