---
page_title: "bivrotha_computed_trait Resource - bivrotha"
subcategory: ""
description: |-
  A computed trait (PRO-11): a counter or aggregate over events, returned on the profile.
---

# bivrotha_computed_trait (Resource)

A computed trait (PRO-11): a counter or aggregate over events, returned on the profile.

API: GET/PUT/DELETE `/api/v1/computed-traits`.

## Example Usage

```terraform
resource "bivrotha_computed_trait" "orders_30d" {
  name        = "orders_30d"
  event       = "purchase"
  agg         = "count"
  window_days = 30
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement)
- `agg` (String, Required)
- `window` (String, Optional) JSON window in place of `window_days`: `{"type":"calendar_month"}` (the month so far), `{"type":"period","start_trait":"billing.period_start"}` (since the date a trait holds) or `{"type":"rolling","days":30}`. Counted in UTC day buckets, so at most 366 days back.
- `expr` (String, Optional) agg `expr` only: a formula over other computed traits and `trait:<path>` values, such as `used / trait:limits.crossposts` or `days_until(trait:billing.period_end)`. A missing operand or a zero divisor gives no value, never 0.
- `aspect` (String, Optional) Also write the value to this number, ratio or score aspect as a derived aspect.
- `event` (String, Optional) Event name; required except for a ratio, a formula, an expr and a completeness set, and not with `events`.
- `events` (String, Optional) JSON list of 1-10 event names counted together, instead of `event` (`*` stands alone).
- `formula` (String, Optional) agg `formula` only: `+ - * /` and parentheses over the names of other number traits (at most 10, 256 characters), e.g. `sales_30d / listings_30d`. No event, window or other setting; a trait a formula reads cannot be deleted.
- `window_days` (Number, Optional) Window, 1-366 days. Leave it out (without `window`) for the lifetime: every event since the trait was defined, history included. Not for a ratio, a formula, an expr and a completeness set.
- `group_by` (String, Optional) count, sum, avg, min, max or most_frequent per value of this event field.
- `max_keys` (Number, Optional) Keys kept with `group_by`, 1-50 (default 20).
- `k` (Number, Optional) top_k: values reported, 1-20 (default 5).
- `ratio` (String, Optional) agg ratio: JSON `{numerator, denominator}`, two other traits.
- `currency` (String, Optional) Keep only amounts in this currency (ISO 4217).
- `convert` (Boolean, Optional) With `currency`: convert other currencies at the rate of the day of each event.
- `net` (Boolean, Optional) Net of refunds: refunds are taken off the amount of their purchase (sum, avg, min, max, first or last over a `field`).
- `property_ids` (String, Optional) JSON list (`jsonencode`) of 1-20 property ids: count only the events of these properties.
- `source_names` (String, Optional) JSON list (`jsonencode`) of 1-20 source names: count only the events these sources sent.
- `aspect` (String, Optional) Standard aspect key the result is written to as a derived value; the aspect's type must fit the aggregate.
- `field` (String, Optional) Event field aggregated.
- `where` (String, Optional) JSON list of {path, op, value}.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_computed_trait.this '<name>'
```
