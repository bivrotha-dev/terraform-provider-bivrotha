---
page_title: "bivrotha_catalog_triggers Resource - bivrotha"
subcategory: ""
description: |-
  The org's catalog triggers (RC-93, one per org): the events item_price_dropped, item_back_in_stock, item_sold, new_item_from_followed_owner and item_matched, each switched on or off with its audience and cap. A trigger the config does not name is left as it is; one named with a setting left out has that setting's default. Switching one on starts it at the newest catalog change. Destroy switches the triggers the config named off.
---

# bivrotha_catalog_triggers (Resource)

The org's catalog triggers (RC-93, one per org): the events item_price_dropped, item_back_in_stock, item_sold, new_item_from_followed_owner and item_matched, each switched on or off with its audience and cap. A trigger the config does not name is left as it is; one named with a setting left out has that setting's default. Switching one on starts it at the newest catalog change. Destroy switches the triggers the config named off.

API: GET/PUT `/api/v1/catalogs/triggers`.

Import with the fixed id `catalog_triggers`.

## Example Usage

```terraform
resource "bivrotha_catalog_triggers" "this" {
  triggers = jsonencode({
    item_price_dropped = { enabled = true, minDropPct = 10, cap = { max = 2, perSecs = 86400 } }
    item_back_in_stock = { enabled = true }
  })
  subject_cap = jsonencode({ max = 4, perSecs = 86400 })
}
```

## Schema

### Arguments

- `triggers` (String, Required) Trigger name -> {enabled (required), catalogs, interactions, windowDays, minDropPct (item_price_dropped only), purpose, cap {max, perSecs}}. Use jsonencode.
- `subject_cap` (String) Most events of all triggers together per person: {max, perSecs}. Default 5 a day. Use jsonencode.

### Read-Only

- `id` (String) The fixed id `catalog_triggers`.
