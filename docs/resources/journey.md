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

A journey can start from a change to a catalog item (`change` is `price_dropped`, `back_in_stock`, `sold`, `created` or `ending_soon`) for the people who showed interest in it. The send step reads the item from `{{trigger.attributes.<name>}}` and `recommend` attaches similar items that are still available:

```terraform
resource "bivrotha_journey" "price_drop" {
  name   = "price-drop"
  status = "live"
  definition = jsonencode({
    entry = {
      type         = "catalog"
      catalog      = "shop"
      change       = "price_dropped"
      min_drop_pct = 10
      audience     = { interaction = ["item_saved", "item_added"], window_days = 30 }
    }
    start = "tell"
    steps = {
      tell = {
        type        = "send"
        destination = "email"
        template    = "price-drop"
        purpose     = "advertising"
        data = {
          item  = "{{trigger.attributes.item_id}}"
          price = "{{trigger.attributes.price}}"
          was   = "{{trigger.attributes.previous_price}}"
        }
        recommend = { strategy = "similar", limit = 3, anchor = "entry_item" }
        next      = "done"
      }
      done = { type = "exit" }
    }
  })
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement)
- `status` (String, Optional) `draft`, `live` or `paused`.
- `enrol_existing` (Boolean, Optional, write-only) Only when `status` changes to `live`: an audience entry that enrols on `enter` also enrols the members already in the audience. Without it only people who join after go-live enter.
- `on_resume` (String, Optional, write-only) Only when a paused journey goes `live`: `continue` (default) runs every overdue enrolment now, `skip_missed` also suppresses the sends that fell due while paused, `shift` moves every wait forward by the pause.
- `running` (String, Optional, write-only) Only when `definition` changes: what happens to the people already in the journey on older versions. `stay` (default) lets them finish on their version, `move` continues them at the step of the same name with the wait restarted, `restart` starts them at the first step, `exit` ends them. Used for that change only.
- `definition` (String, Optional) JSON, use `jsonencode`. At most 200 steps and waits of up to 366 days; see the journey limits in `GET /api/v1/limits`.

The `definition` accepts the journey fields added for sending:

- A send step's `data`: a map of keys to values, references (`{"ref": "attributes.plan"}`) or `{"recommend": ...}` lists, resolved when the send is made and carried to the message.
- A send step's `priority` and `expires_secs` for in-app messages.
- A wait step's `of_step`: the name of a send step; the wait is released only by a delivery result (opened, clicked) of that step's own send.
- A wait step's `max_hold_secs`: how long a held send waits for a quiet window before it goes out.
- A journey's `throttle`: at most `max` sends per window across the journey, the rest wait for the next window.
- A journey's `frequency_cap`: one `{max, per_secs}` entry, or a list of up to 8; an entry with `channel` and/or `category` counts and limits only the sends of that channel and/or category.
- A journey's `quiet_hours` with `tz` (`profile` for the person's own time zone, or an IANA name such as `Europe/London`), `fallback_tz` for a person with none, and `weekdays` (1 Monday to 7 Sunday); a journey's `priority` (0 to 100).
- A `wait_until` step: `local_time` (`HH:MM`), `weekdays`, `tz` and `fallback_tz`; it waits for the next such time in the person's zone.
- A journey's `goal`: `{event, where, window_secs, value_attr}`, the event that counts as a conversion within `window_secs` (60 to 31536000) of entry, with the revenue read from `value_attr`; `exit_on_goal = true` ends the person's run when they convert.
- A send step's `category`, `transactional` (skips quiet hours, caps and the throttle), `send_at = "best_hour"` with `fallback_hour`, `send_at = { lookalike = "best_send_hour", fallback_hour = 9 }` (the hour the person's nearest neighbours engage in most, on the person's own clock), a `recommend` block (`slot` or `strategy`, `limit`, `min_items`, `skip_if_not_personal`: the items are ranked when the message is delivered and a thin or non-personal send is left out), `destinations` with `first = "reachable"`, and `on_suppressed`, `on_fail` and `await_secs` for the paths out of a send.

Their exact names and limits are in the API reference of `POST /journeys`.

### Read-Only

- `id` (String) Resource id.
- `version` (Number) The journey's current version number, read after each publish.

## Import

```shell
terraform import bivrotha_journey.this '<journey id>'
```
