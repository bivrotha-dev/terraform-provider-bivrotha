---
page_title: "bivrotha_profile_state_rules Resource - bivrotha"
subcategory: ""
description: |-
  The rules behind a profile's intent and lifecycle, for the org or one property.
---

# bivrotha_profile_state_rules (Resource)

The rules behind a profile's intent (browse, research, compare, purchase_ready) and lifecycle (new, returning,
engaged, lapsing): the window, the events that mean purchase-ready, compare or research, the idle limit and the
session thresholds. Without `property_id` they are the org's; a property's rules replace the org's wholesale.
Every attribute you leave out takes the default, and each apply replaces the scope's rules. Destroy drops them,
so the next level up applies again. See [profile state](https://bivrotha.com/docs/concepts/profile-state).

API: PUT/DELETE `/api/v1/profiles/state-rules`, read via GET `/api/v1/profiles/state-rules`.

Import with `org` for the org's rules, or the property id.

## Example Usage

```terraform
resource "bivrotha_profile_state_rules" "org" {
  intent = jsonencode({
    windowDays          = 14
    purchaseReadyEvents = ["offer_made", "purchase"]
  })
}

resource "bivrotha_profile_state_rules" "shop" {
  property_id     = bivrotha_property.shop.id
  lifecycle_rules = jsonencode({ lapsingAfterDays = 60, activityEvents = ["listing_sold", "session_started"] })
}
```

## Schema

- `property_id` (String, Optional) A property of the org; unset for the org's own rules. Changing it recreates the resource.
- `lifecycle_rules` (String, Optional) JSON object (use `jsonencode`): `lapsingAfterDays`, `newMaxSessions`, `engagedMinSessions`, `engagedWithinDays`, `sessionEvents`, `activityEvents`. Give only the fields you change.
- `intent` (String, Optional) JSON object (use `jsonencode`): `windowDays`, `purchaseReadyEvents`, `compareEvents`, `researchEvents`, `viewEvents`, `researchMinViews`. Give only the fields you change.
- `id` (String, Read-only) The property id, or `org`.
- `updated_at` (String, Read-only) When the rules last changed.
