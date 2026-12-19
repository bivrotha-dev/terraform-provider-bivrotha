---
page_title: "bivrotha_preference_definition Resource - bivrotha"
subcategory: ""
description: |-
  A custom preference key (PREF-3). The standard keys are built in and not managed here.
---

# bivrotha_preference_definition (Resource)

A custom preference key (PREF-3). The standard keys are built in and not managed here.

API: GET/PUT/DELETE `/api/v1/preferences/definitions`.

## Example Usage

```terraform
resource "bivrotha_preference_definition" "digest" {
  key     = "digest_frequency"
  type    = "enum"
  allowed = ["daily", "weekly", "never"]
}

# A key bound to an item field: recommendations never show items of these sellers.
resource "bivrotha_preference_definition" "blocked_shops" {
  key          = "blocked_shops"
  type         = "string_list"
  match_field  = "owner"
  match_effect = "exclude"
}
```

## Schema

### Arguments

- `key` (String, Required, forces replacement)
- `type` (String, Required)
- `allowed` (List of String, Optional)
- `description` (String, Optional)
- `match_field` (String, Optional) Item field the key is matched against (string_list or enum_list): id, brand, category, owner, locale, currency or attributes.<key>. Set with match_effect.
- `match_effect` (String, Optional) exclude drops an item whose field is one of the person's values; boost ranks it higher (needs consent).

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_preference_definition.this '<key>'
```
