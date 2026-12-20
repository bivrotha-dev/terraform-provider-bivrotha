---
page_title: "bivrotha_prediction Resource - bivrotha"
subcategory: ""
description: |-
  A prediction model spec. An edit clears trained weights so the next run retrains. Destroy retires the model.
---

# bivrotha_prediction (Resource)

A prediction model spec. An edit clears trained weights so the next run retrains. Destroy retires the model.

API: GET/POST/DELETE `/api/v1/predictions`.

## Example Usage

```terraform
resource "bivrotha_prediction" "churn" {
  name     = "churn"
  features = ["events", "events_7d", "recency_days", "count.purchase"]
  purpose  = "PURPOSE_ANALYTICS"
}

# how much one customer will spend in the next 90 days
resource "bivrotha_prediction" "spend" {
  name     = "spend_90d"
  kind     = "value"
  features = ["events", "events_7d", "recency_days", "count.purchase"]
  purpose  = "PURPOSE_ANALYTICS"
  target   = jsonencode({ type = "sum", event = "purchase", path = "revenue" })
}

# which of three events comes first
resource "bivrotha_prediction" "next" {
  name     = "next_event_30d"
  kind     = "next_event"
  features = ["events", "active_days", "recency_days"]
  purpose  = "PURPOSE_ANALYTICS"
  classes  = ["connected_a", "connected_b", "connected_c"]
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement)
- `features` (List of String, Required)
- `purpose` (String, Required) `PURPOSE_*`.
- `l2` (Number, Optional) Defaults to 0.01.
- `learning_rate` (Number, Optional) Defaults to 0.5.
- `epochs` (Number, Optional) Defaults to 200.
- `holdout_pct` (Number, Optional) Defaults to 20.
- `min_examples` (Number, Optional) Defaults to 100.
- `kind` (String, Optional) `value`, `next_event`, `uplift`, `time_to_event` (days until the event of `label`, with the chance of it within 7 to 90 days) or `category` (the `label_attribute` value of the next event of `label`); leave it out for the yes-or-no model. The other kinds score people only.
- `target` (String, Optional) kind `value`: JSON (use `jsonencode`) `{type = "sum", event, path}`, `{type = "days_to_next", event}` or `{type = "revenue", currency}` (the net revenue, purchases less refunds, in one currency; without `currency` the org's main one; the horizon is up to 365 days).
- `label_attribute` (String, Optional) kind `category`: the top-level attribute of the label event whose value the model predicts (default `category`).
- `classes` (List of String, Optional) kind `next_event`: 2 to 20 events; the model says which comes first.
- `uplift` (String, Optional) kind `uplift`: JSON `{journey_id, goal_event}` of a journey with `holdout_pct`.
- `label` (String, Optional) What the model predicts as JSON (use `jsonencode`): `{any_of = [{event, where = [{path, op, value}]}], absent}`. Positive when the person does any listed event (with its conditions) within the horizon, or none of them with `absent`.
- `anchor_event` (String, Optional) Score each person from their own first occurrence of this event (or the milestone of this key) instead of from the same moment for everyone; needs `anchor_observe_hours`. A yes-or-no person model only.
- `anchor_observe_hours` (Number, Optional) With `anchor_event`: the hours after the anchor the features are read from (1 to 720). A person is scored once this window has closed, while the horizon is still open.
- `population_audience_id` (String, Optional) Id of the audience the model trains and scores on (training uses who was in it at the cut-off). Leave it out for everyone with events.
- `activity_events` (List of String, Optional) The events that count as the person being active: the `*` label and the base features count only these. Leave it out for any event.
- `property_id` (String, Optional) Train and score on this property's events only. Joined with `property_ids`.
- `property_ids` (List of String, Optional) Train and score on these properties' events only (at most 20). Leave it out for every property.
- `aspect` (String, Optional) A standard aspect the model fills with its score, such as `predictions_scores.churn_probability`. It must be a standard aspect with source `inferred`, no explicit consent and a ratio, a 0..100 score or a number from 0 to 1; one active model fills an aspect (409 `aspect_taken`). Leave it out for none.
- `split` (String, Optional) How the hold-out numbers are measured: `time` (fit on an earlier snapshot, judge a later one) or `subject` (held-out people of one snapshot; the default of this resource).

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_prediction.this '<name>'
```
