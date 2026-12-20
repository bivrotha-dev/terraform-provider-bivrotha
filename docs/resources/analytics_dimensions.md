---
page_title: "bivrotha_analytics_dimensions Resource - bivrotha"
subcategory: ""
---

# bivrotha_analytics_dimensions (Resource)

The attribute paths kept on every stored event as analytics dimensions (AJ-92), one per org. Each entry is an event name (default `*`, every event) and a path of 1 to 4 keys joined by a dot (`item.category`), read in analytics as `attr.<path>`. Events keep up to 64 scalar attributes, the declared paths first; nothing is kept for an event whose attributes fail the sensitivity scan. The list is the whole truth: a path left out stops being kept on new events (values already stored stay), and destroy empties the list. Backfilling older events is a separate call (POST /analytics/dimensions/backfill). Needs `schemas.manage`.
API: GET/PUT `/api/v1/analytics/dimensions`.

Import with the fixed id `analytics_dimensions`.

## Example Usage

```terraform
# Keep the item category of listings and the plan of every event as dimensions.
resource "bivrotha_analytics_dimensions" "this" {
  dimensions = jsonencode([
    { event = "listing_created", path = "item.category" },
    { path = "plan" },
  ])
}
```

## Schema

- `dimensions` (String) JSON list of declared dimensions, [{"event": "listing_created", "path": "item.category"}, {"path": "plan"}]; at most 64 per event name and 200 in all.
