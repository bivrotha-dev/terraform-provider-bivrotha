---
page_title: "bivrotha_billing_limits Resource - bivrotha"
subcategory: ""
description: |-
  The org's spend cap and lookup budgets (OP-38).
---

# bivrotha_billing_limits (Resource)

The org's spend cap and lookup budgets (OP-38). `monthly_spend_cap_usd` is the most overage, in USD, a month may bill (`0` never bills past the plan; leave it out for no cap). `on_cap` says what happens at 100% of it: `alert` (notices only), `block_reads` (lookups answer 429 `quota_exceeded` with scope `spend_cap`) or `non_personal` (lookups answer without a profile, `personalized: false`, and are not counted). `lookup_budgets` is a JSON list of `{scope: property|key, id, monthlyLookupBudget}`: a key or property over its budget answers 429 with scope `key_budget` or `property_budget`, the others still answer. Events are never blocked by the cap. There is one per org; destroy removes the cap and every budget. An org that pays through another org cannot set it (409 `billed_by_linked_org`): set it on the payer. Needs `org.manage`.

API: GET/PUT `/api/v1/billing/limits`.

## Example Usage

```terraform
# Bill at most 50 USD of overage a month; at the cap lookups answer without a profile.
resource "bivrotha_billing_limits" "this" {
  monthly_spend_cap_usd = 50
  on_cap                = "non_personal"

  # One key may count at most 100,000 lookups a month; the others keep answering.
  lookup_budgets = jsonencode([
    { scope = "key", id = bivrotha_service_account.batch_job.id, monthlyLookupBudget = 100000 },
  ])
}
```

## Schema

### Arguments

- `monthly_spend_cap_usd` (Number, Optional) The most overage, in USD, a month may bill; `0` never bills past the plan; unset is no cap.
- `on_cap` (String, Optional) At 100% of the cap: `alert`, `block_reads` or `non_personal`. Default `alert`.
- `lookup_budgets` (String, Optional) JSON list (`jsonencode`) of `{scope = "property" or "key", id = the property or key id, monthlyLookupBudget = lookups a UTC month may count}`. Unset is no budgets.

### Read-Only

- `id` (String) Resource id: `billing_limits`.

## Import

```shell
terraform import bivrotha_billing_limits.this billing_limits
```
