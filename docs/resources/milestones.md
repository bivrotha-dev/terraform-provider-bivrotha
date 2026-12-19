---
page_title: "bivrotha_milestones Resource - bivrotha"
subcategory: ""
---

# bivrotha_milestones (Resource)

The org's milestones (MK-18): first-time events in stage order. The list replaces the saved one. Destroy removes every milestone.
API: GET/PUT `/api/v1/milestones`.

Import with the fixed id `milestones`.

## Example Usage

```terraform
resource "bivrotha_milestones" "this" {
  stage_aspect = "account.onboarding_stage"
  milestones = jsonencode([
    { key = "signup", event = "signup", stageValue = "profile" },
    { key = "first_listing", event = "listing_created", aspect = "marketplace_seller.first_listing_at", stageValue = "setup" },
    { key = "first_sale", event = "sale_recorded", aspect = "marketplace_seller.first_sale_at", stageValue = "first_value" },
  ])
}
```

## Schema

- `milestones` (String, Required) JSON list, in stage order, of `{key, event, where, aspect, stageValue, scope}`.
- `stage_aspect` (String) An enum aspect that holds the stage, e.g. `account.onboarding_stage`.
