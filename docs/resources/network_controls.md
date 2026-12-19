---
page_title: "bivrotha_network_controls Resource - bivrotha"
subcategory: ""
---

# bivrotha_network_controls (Resource)

What one property shares with the network (NET-4): allow and block lists for taxonomy branches, events and sites, and `require_group`. Every write replaces the controls. Destroy saves empty controls (everything may cross, as the sharing mode allows).
API: GET/PUT `/api/v1/properties/{id}/network`.

Import with the property id.

## Example Usage

```terraform
resource "bivrotha_network_controls" "shop" {
  property_id    = bivrotha_property.shop.id
  blocked_events = ["search"]
  # an event that names no group (groupId) is never shared
  require_group = true
}
```

## Schema

- `property_id` (String, required, forces replacement) Property id.
- `shared_branches` (List of String) Taxonomy branches that may cross; empty means every branch.
- `blocked_branches` (List of String) Taxonomy branches that never cross; a blocked branch beats an allowed one.
- `shared_events` (List of String) Event names that may cross; empty means every event.
- `blocked_events` (List of String) Event names that never cross.
- `allowed_sites` (List of String) Other members (org ids or domains) this property works with.
- `blocked_sites` (List of String) Other members (org ids or domains) it never works with.
- `allowed_niches` (List of String) Other members by category (taxonomy branches).
- `blocked_niches` (List of String) Other members by category it never works with.
- `require_group` (Boolean) An event that names no group (groupId) is never shared with the network, so a call site that forgot the group fails closed. Default false.
