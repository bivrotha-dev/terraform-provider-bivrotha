---
page_title: "bivrotha_rights_policy Resource - bivrotha"
subcategory: ""
---

# bivrotha_rights_policy (Resource)

How requests that reach the platform directly (the public rights page, the regulator list) are handled for the org (one per org). `auto` files the request at once; `notify_then_auto` files it after `auto_after_days` unless the controller decides first; `controller_approves` never files without a decision. An org whose properties are all private can only use `controller_approves`. Destroy leaves the policy in place: an org with no policy gets the default of its role.
API: GET/PUT `/api/v1/consent/rights-policy`.

Import with the fixed id `rights_policy`.

## Example Usage

```terraform
resource "bivrotha_rights_policy" "this" {
  mode            = "notify_then_auto"
  auto_after_days = 7
  contact_url     = "https://example.com/privacy"
}
```

## Schema

- `mode` (String, required) `auto`, `notify_then_auto` or `controller_approves`.
- `auto_after_days` (Number) Days before `notify_then_auto` files the request (1 to 30). Default 7.
- `due_soon_days` (Number) How many days before a deadline the reminder is sent (1 to 30). Default 7.
- `contact_url` (String) An https page where people can reach the site; shown on the person's status page. Empty clears it.
