---
page_title: "bivrotha_property Data Source - bivrotha"
subcategory: ""
description: |-
  Looks up a property by id.
---

# bivrotha_property (Data Source)

Looks up a property by id.

## Example Usage

```terraform
data "bivrotha_property" "web" {
  id = "00000000-0000-0000-0000-000000000000"
}
```

## Schema

### Arguments

- `id` (String, Required)

### Read-Only

- `org_id`, `niche_node`, `secondary_niche_node`, `sharing_mode`, `environment`, `public_key`, `created_at`, `dashboard_url` (String); `domains`, `trusted_proxies` (List of String); `test_mode` (Boolean)
