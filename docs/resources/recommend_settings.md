---
page_title: "bivrotha_recommend_settings Resource - bivrotha"
subcategory: ""
---

# bivrotha_recommend_settings (Resource)

The org's recommendation settings (one per org): how much each event counts toward taste, popularity and the learned model (signal weights), the default size system and the popularity half-life. An entry left out has its published default. Destroy puts every entry back to its default.
API: GET/PUT `/api/v1/recommend/settings`.

Import with the fixed id `recommend_settings`.

## Example Usage

```terraform
resource "bivrotha_recommend_settings" "this" {
  signal_weights = jsonencode({
    popularity = { offer_made = 10, item_saved = 4 }
    taste      = { item_shared = 2 }
  })
  size_system    = "US"
  half_life_days = 14
}
```

## Schema

- `signal_weights` (String) Consumer (taste, popularity, learned) -> event (item_viewed, item_shared, item_saved, item_added, offer_made, bid_placed, purchase) -> weight 0 to 20. List only what the org changes; use jsonencode.
- `size_system` (String) The org's default size system.
- `half_life_days` (Number) Half-life of popularity and co-visit counts in days, 1 to 365 (default 7).
