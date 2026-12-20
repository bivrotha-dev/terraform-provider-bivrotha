---
page_title: "bivrotha_audience Resource - bivrotha"
subcategory: ""
description: |-
  An audience (segment) definition.
---

# bivrotha_audience (Resource)

An audience (segment) definition.

API: POST/GET `/api/v1/audiences`, PUT/DELETE `/api/v1/audiences/{id}`.

## Example Usage

```terraform
resource "bivrotha_audience" "buyers" {
  name       = "recent-buyers"
  definition = jsonencode({ version = 2, root = { op = "leaf", predicate = { type = "event", name = "order.placed", where = [], op = "gte", count = 1, window_days = 30 } } })
  purpose    = "analytics"
  usage      = "export"
  k_min      = 50
}

# An exact window: added an item to the cart, and did not buy within an hour of it.
# Windows are in days (window_days, within_days) or exact seconds (window_secs, within_secs).
# Spell out the defaults (where, op, then_absent) so the stored definition matches the plan.
resource "bivrotha_audience" "abandoned_cart" {
  name       = "abandoned-cart-1h"
  definition = jsonencode({ version = 2, root = { op = "leaf", predicate = { type = "sequence", first = "add_to_cart", then = "purchase", then_absent = true, within_secs = 3600, window_days = 30 } } })
  purpose    = "analytics"
  usage      = "first_party"
  k_min      = 1
}

# One audience per group (a store, a team): the rules marked group = "$group" count that group's
# events, and each person is a member per group. `parameter` is fixed at creation: changing it
# replaces the audience. Writing "parameter": "group" inside the definition JSON means the same.
resource "bivrotha_audience" "store_savers" {
  name       = "store-savers"
  parameter  = "group"
  definition = jsonencode({ version = 2, root = { op = "leaf", predicate = { type = "event", name = "item_saved", group = "$group", where = [], op = "gte", count = 1, window_days = 30 } } })
  purpose    = "analytics"
  usage      = "first_party"
  k_min      = 5
}

# An audience that reads another (AJ-7): everyone who bought, except the internal and test accounts.
# Put the other audience's id inside jsonencode: the reference is also the order Terraform creates
# them in (the audience that is read first). Audiences may read each other 5 levels deep, never in a loop.
resource "bivrotha_audience" "internal" {
  name       = "internal-and-test"
  definition = jsonencode({ version = 2, root = { op = "leaf", predicate = { type = "trait", path = "account.internal", op = "eq", value = true } } })
  purpose    = "analytics"
  usage      = "first_party"
  k_min      = 1
}

resource "bivrotha_audience" "real_buyers" {
  name = "real-buyers"
  definition = jsonencode({ version = 2, root = { op = "and", children = [
    { op = "leaf", predicate = { type = "event", name = "order.placed", where = [], op = "gte", count = 1, window_days = 90 } },
    { op = "leaf", predicate = { type = "audience", id = bivrotha_audience.internal.id, member = false } },
  ] } })
  purpose = "analytics"
  usage   = "first_party"
  k_min   = 1
}

# A sum, and a sequence tied to the same cart: spent 200 in 90 days; added to a cart and did not
# buy that cart within a day.
resource "bivrotha_audience" "big_spenders" {
  name       = "big-spenders"
  definition = jsonencode({ version = 2, root = { op = "leaf", predicate = { type = "event", name = "order.placed", where = [], agg = "sum", property = "total.amount", op = "gte", value = 200, window_days = 90 } } })
  purpose    = "analytics"
  usage      = "first_party"
  k_min      = 1
}

resource "bivrotha_audience" "abandoned_same_cart" {
  name       = "abandoned-same-cart"
  definition = jsonencode({ version = 2, root = { op = "leaf", predicate = { type = "sequence", steps = [{ name = "add_to_cart" }, { name = "order.placed" }], match_on = ["cart_id"], then_absent = true, within_days = 1, window_days = 7 } } })
  purpose    = "analytics"
  usage      = "first_party"
  k_min      = 1
}
```

A static list with a webhook that names the event and one trait:

```terraform
resource "bivrotha_audience" "vip_list" {
  name  = "vip-list"
  kind  = "static"
  usage = "first_party"
  k_min = 1

  webhook = {
    features = "none"
    traits   = ["plan"]
  }
}
```

## Schema

### Arguments

- `name` (String, Required) Unique name.
- `definition` (String, Required unless `kind` is `static`) Audience definition v2 as JSON, use `jsonencode`. JSON Schema: `GET /api/v1/audiences/schema`. Windows are in days or exact seconds (`window_secs`, `within_secs`, 60 s to 31 days); a rule that is true for everyone or no one is refused.
- `kind` (String, Optional) `dynamic` (default: members come from `definition`) or `static` (a list: no definition; members are added by hand, by file or with `bivrotha audience members add`, and leave only when removed or expired). Fixed at creation: changing it replaces the audience.
- `webhook` (Attributes, Optional) What the audience_entered / audience_exited webhooks of this audience carry. Left out: every feature, no traits, the event.
  - `features` (String, Optional) What `profile.features` carries: `all` (default), `none`, or a JSON array of feature keys (use `jsonencode`).
  - `traits` (List of String, Optional) Trait paths put in `profile.traits`, at most 50. Only values the audience's purpose may read are sent.
  - `event` (Boolean, Optional) Whether the webhooks carry the event that caused the change. Defaults to true.
- `purpose` (String, Optional) Defaults to `analytics`.
- `usage` (String, Optional) `first_party`, `export`, `advertising` or `network`. Defaults to `export`. Only `first_party` allows `k_min` below 50.
- `k_min` (Number, Optional) Minimum audience size. Defaults to 50.
- `property_ids` (List of String, Optional) Count the events of these properties only (at most 20 property ids). Omit for every property of the organization. Traits, preferences and scores stay organization-wide.
- `parameter` (String, Optional) `group` evaluates the one definition once per group (a store, a team): the event and sequence rules marked `"group": "$group"` count that group's events and each person is a member per group. Fixed when the audience is created; changing it replaces the audience. The same as `"parameter": "group"` inside the definition JSON: set one of the two (both with different values is `422 parameter_conflict`).

### Read-Only

- `dashboard_url` (String) Absolute dashboard URL of this resource. Read-only.
- `id` (String) Audience id.

## Import

Import by the audience id:

```shell
terraform import bivrotha_audience.example <id>
```
