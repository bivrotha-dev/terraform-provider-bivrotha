---
page_title: "bivrotha_interest_settings Resource - bivrotha"
subcategory: ""
---

# bivrotha_interest_settings (Resource)

How the org's interests are built (one per org): how much each event adds (event_weights), how fast a private interest fades (half_life_days), what a purchase does to an interest (after_purchase) and the event attributes that become private interest kinds (interest_attributes). A score is min(1, sum of weight x 0.5^(age / half-life)). A field left out has its default. Destroy puts every field back to its default.
API: GET/PUT `/api/v1/interests/settings`.

Import with the fixed id `interest_settings`.

## Example Usage

```terraform
resource "bivrotha_interest_settings" "this" {
  event_weights = jsonencode({
    item_viewed = 1
    item_saved  = 3
    offer_made  = 5
    purchase    = 8
  })
  half_life_days = jsonencode({ brand = 120, category = 60, era = 365 })
  after_purchase = jsonencode([
    { node = "private/category/coat", mode = "satisfied", days = 30 },
    { node = "private/category/trading-cards", mode = "boost", boost = 2 },
  ])
  interest_attributes = jsonencode([
    { attribute = "category" },
    { attribute = "brand" },
    { attribute = "era" },
    { attribute = "price", bands = [25, 75] },
  ])
}
```

## Schema

- `event_weights` (String) JSON object of event name to weight, 0 to 20 ({"offer_made": 5, "item_viewed": 1}); 0 builds no interest, a name not listed counts default_event_weight.
- `default_event_weight` (Number) Weight of an event name event_weights does not list, 0 to 20.
- `half_life_days` (String) JSON object of private interest kind to half-life in days, 1 to 3650 ({"brand": 120, "era": 365}).
- `default_private_half_life_days` (Number) Half-life in days of a private kind half_life_days does not list, 1 to 3650.
- `purchase_events` (String) JSON list of event names that are a purchase (1 to 20; default ["purchase"]).
- `after_purchase` (String) JSON list of what a purchase does to an interest, [{"node": "private/category/coat", "mode": "satisfied", "days": 30}]: mode is boost (times boost, 1 to 20), neutral (no signal) or satisfied (the interest is left out of recommendations for days, 1 to 365). Up to 200 rules.
- `default_after_purchase` (String) boost or neutral: what a purchase does to an interest after_purchase does not list.
- `interest_attributes` (String) JSON list of the event attributes that become private interests, [{"attribute": "era"}, {"attribute": "price", "bands": [25, 75]}] (at most 12; default category and brand). `size` and sensitive terms are refused. A property can set its own list.
