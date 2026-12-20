---
page_title: "bivrotha_lookalike_config Resource - bivrotha"
subcategory: ""
description: |-
  The org's lookalike settings (one per org).
---

# bivrotha_lookalike_config (Resource)

The org's lookalike settings (one per org): neighbours per query (`k`, never below 50), outcome horizon,
outcomes, network opt-in (needs sharing mode network or collab) and differential privacy. A `k` below 50
fails the plan's apply; it is never clamped. Destroy restores the defaults (k 50, 30 days, no network,
DP off on site scope).

API: GET/PUT `/api/v1/lookalike/config`.

Import with the fixed id `lookalike_config`.

## Example Usage

```terraform
resource "bivrotha_lookalike_config" "this" {
  k              = 200
  horizon_days   = 30
  outcomes       = ["conversion", "aov", "categories", "next_items", "channel"]
  network_opt_in = false
  dp_epsilon     = 1.0
}
```

## Schema

- `k` (Number) Neighbours per query, 50 to 1000. Default 50.
- `horizon_days` (Number) Days after a neighbour's as-of time its outcomes count, 7 to 180. Default 30.
- `outcomes` (List of String) Outcomes computed; unset = all.
- `network_opt_in` (Boolean) Contribute to and query the network index. Default false.
- `block_weights` (String) JSON object of embedding block weights (use `jsonencode`).
- `dp_epsilon` (Number) Laplace noise budget per site-scope query; unset = off. Network scope is always noised.
- `ltv_stream` (String) The revenue stream a customer's value is read from (the best_customers seed, the value features and the lifetime-value quantiles): `revenue` (default; purchase and subscription revenue), `gmv`, `fees`, `tax`, `shipping`, `payout`, `refund`, `platform_revenue` or `credit`. A stream is never added to another. A change queues an index rebuild. Destroy sets it back to `revenue`.
- `schema` (String) The vector schema: `lk.v1` (default) or `lk.v2`, which gives brands (64 slots, from 8), sizes, campaigns, countries and landing pages more slots so fewer values share one, at about 24% more storage per indexed profile (658 against 530 bytes). A change builds the new index beside the old one and answers switch when it is ready. Unset leaves the current schema. Destroy sets it back to `lk.v1`.
