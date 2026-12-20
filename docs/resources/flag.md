---
page_title: "bivrotha_flag Resource - bivrotha"
subcategory: ""
description: |-
  A feature flag or experiment of a property. Writes to a prod property need `confirm_environment = "prod"` on the provider.
---

# bivrotha_flag (Resource)

A feature flag or experiment of a property. Writes to a prod property need `confirm_environment = "prod"` on the provider.

API: PUT/GET/DELETE `/api/v1/flags?propertyId=`.

## Example Usage

```terraform
resource "bivrotha_flag" "checkout" {
  property_id     = bivrotha_property.shop.id
  key             = "checkout_v2"
  enabled         = true
  default_variant = "control"
  variants        = jsonencode([{ key = "control", weight = 50 }, { key = "new", weight = 50 }])
  rollout_pct     = 100
}
```

## Schema

### Arguments

- `property_id` (String, Required, forces replacement) Property id.
- `key` (String, Required, forces replacement) Flag key.
- `enabled` (Bool, Required)
- `default_variant` (String, Required) Variant served outside the rollout.
- `variants` (String, Optional) JSON list of `{key, weight}`. Defaults to `[]`.
- `audience` (String, Optional) Audience id to target.
- `rollout_pct` (Number, Optional) Defaults to 100.
- `purpose` (String, Optional) `personalization` (default) or `necessary`: an operational flag (kill switch, staged rollout) served without personalization consent. A necessary flag cannot target by audience or prediction score. Defaults to `personalization`.
- `bucket_by` (String, Optional) What the bucket is hashed on: `subject` (default), `first_seen_id` (the variant survives signup) or `group:<kind>`. Defaults to `subject`.
- `prerequisites` (String, Optional) JSON list of `{flag, variant}` (use `jsonencode`, at most 5): flags of the property that must serve the variant to the same subject first, else this flag serves its default. No cycles. Defaults to `[]`.
- `exclusion_group` (String, Optional) Exclusion group: flags of one group split the population so nobody is assigned by two of them. Needs `exclusion_share`.
- `exclusion_share` (Number, Optional) Percent of the exclusion group this flag owns (above 0, at most 100). The server allocates the range and keeps it until the share changes; a group with less free is refused.
- `guardrails` (String, Optional) JSON list of `{event, max_drop_pct}`: rollout guardrails compared before/after the rollout; a breach kills the flag. Defaults to `[]`.
- `rollout_plan` (String, Optional) JSON list of `{pct, hold_secs}` (use jsonencode): a staged rollout of at most 10 steps with a strictly rising pct. An enabled flag serves the first step and moves to the next once the hold has passed and no guardrail is breached; the last step needs no hold. Defaults to `[]`.
- `guardrail_baseline_days` (Number, Optional) Days before the rollout used as the guardrail baseline (1 to 28). Defaults to 7.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_flag.this '<property_id>/<key>'
```
