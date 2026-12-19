---
page_title: "bivrotha_profile_panel Resource - bivrotha"
subcategory: ""
---

# bivrotha_profile_panel (Resource)

The support panel layout: which extra sections, trait keys and how many rows `GET /profiles/panel` answers when a call names none of its own. Destroy restores the plain panel.
API: GET/PUT `/api/v1/profiles/panel/layout`.

Import with the fixed id `profile_panel`.

## Example Usage

```terraform
resource "bivrotha_profile_panel" "this" {
  include = ["computed", "groups"]
  traits  = ["plan", "store_count"]
  top     = 5
}
```

## Schema

- `include` (List of String) Extra sections: `computed`, `preferences`, `groups`.
- `traits` (List of String) Up to 20 trait keys, answered under `traits` in this order.
- `top` (Number) Rows of interests and last actions, 1 to 20. Default 5.
