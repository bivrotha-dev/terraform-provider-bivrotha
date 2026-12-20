---
page_title: "bivrotha_score Resource - bivrotha"
subcategory: ""
description: |-
  A score defined by a formula: weighted terms over a trait, a computed trait, an audience or another score; the score is the weighted mean and its band the first band it is below.
---

# bivrotha_score (Resource)

A score defined by a formula: weighted terms over a trait, a computed trait, an audience or another score, each turned into 0..1. The score is the weighted mean and its band the first band it is below. The name is shared with predictions; an org keeps at most 20 scores of at most 20 terms.

API: GET/PUT/DELETE `/api/v1/scores/{name}`.

## Example Usage

```terraform
resource "bivrotha_score" "account_health" {
  name = "account_health"
  terms = jsonencode([
    {
      id        = "listing_recency"
      weight    = 2
      input     = { type = "computed", name = "days_since_last_listing" }
      transform = { type = "linear", min = 0, max = 30 }
      invert    = true
    },
    {
      id        = "dead_connection"
      weight    = 3
      input     = { type = "audience", audienceId = "0190a1b2-c3d4-4e5f-8a9b-0c1d2e3f4a5b" }
      transform = { type = "present" }
      invert    = true
    },
  ])
  bands = jsonencode([
    { name = "critical", below = 0.4 },
    { name = "at_risk", below = 0.7 },
    { name = "healthy" },
  ])
  aspect      = "account.account_health"
  band_values = jsonencode({ critical = "critical", at_risk = "at_risk", healthy = "healthy" })
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement) Score name (`^[A-Za-z0-9_]{1,64}$`).
- `terms` (String, Required) JSON list of terms (use `jsonencode`), at most 20: `{id, weight, input, transform, invert, missing}`.
- `bands` (String, Required) JSON list of 2 to 7 bands in ascending order: `{name, below}`; the last band has no `below`.
- `aspect` (String, Optional) An enum aspect the band fills as a derived value.
- `band_values` (String, Optional) JSON map of band name to the aspect value it fills.
- `purpose` (String, Optional) The purpose the score serves. Defaults to `analytics`.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_score.this '<name>'
```
