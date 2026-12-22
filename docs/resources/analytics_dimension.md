---
page_title: "bivrotha_analytics_dimension Resource - bivrotha"
subcategory: ""
---

# bivrotha_analytics_dimension (Resource)

One attribute path kept on every stored event as an analytics dimension (AJ-92): an event name (default `*`, every event) and a path of 1 to 4 keys joined by a dot (`item.category`), read in analytics as `attr.<path>`. Other dimensions of the org are left as they are, so declare dimensions either with this resource, one per path, or with `bivrotha_analytics_dimensions`, the whole list, not both: the list resource would remove the paths this one declares. Destroy stops keeping the path on new events (values already stored stay). Needs schemas.manage.

API: GET/PUT `/api/v1/analytics/dimensions` (the API replaces the whole set; the resource reads it, adds or removes its own pair and writes it back).

Import with `<event>:<path>`, e.g. `terraform import bivrotha_analytics_dimension.category "listing_created:item.category"`.

## Example Usage

```terraform
# Keep the item category of listing_created events as a dimension; other dimensions of the org stay.
resource "bivrotha_analytics_dimension" "category" {
  event = "listing_created"
  path  = "item.category"
}
```

## Schema

- `path` (String, Required) The attribute path, 1 to 4 keys joined by a dot, e.g. `item.category`. Changing it recreates the resource.
- `event` (String) The event name the path is kept on; `*` is every event. Default `*`. Changing it recreates the resource.
- `id` (String, Read-only) `<event>:<path>`.
