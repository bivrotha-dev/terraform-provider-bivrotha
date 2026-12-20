---
page_title: "bivrotha_preference_definition Resource - bivrotha"
subcategory: ""
description: |-
  A preference key: a custom key (PREF-3), or the settings row of a standard key (label, translations, group, order, max_items, inference). A standard key's type is built in.
---

# bivrotha_preference_definition (Resource)

A preference key: a custom key (PREF-3), or the settings row of a standard key (label, translations, group, order, max_items, inference). A standard key's type is built in.

API: GET/PUT/DELETE `/api/v1/preferences/definitions`.

## Example Usage

```terraform
resource "bivrotha_preference_definition" "digest" {
  key     = "digest_frequency"
  type    = "enum"
  allowed = ["daily", "weekly", "never"]

  label         = "Digest"
  labels        = jsonencode({ de = "Zusammenfassung" })
  display_group = "Email"
  order         = 2
}

# a list of objects, at most 3 entries
resource "bivrotha_preference_definition" "measurements" {
  key       = "measurements"
  type      = "object_list"
  max_items = 3
  fields = jsonencode([
    { name = "part", type = "enum", allowed = ["chest", "waist"], required = true },
    { name = "cm", type = "number", required = true },
  ])
}

# settings of a standard key: its label, and no inference of a category from interests
resource "bivrotha_preference_definition" "category" {
  key   = "category"
  type  = "string_list"
  infer = "off"
}

# A key bound to an item field: recommendations never show items of these sellers.
resource "bivrotha_preference_definition" "blocked_shops" {
  key   = "blocked_shops"
  type  = "string_list"
  match = jsonencode({ field = "owner", mode = "exclude" })
}
```

Deleting a key that people still hold values for fails with `409 preference_in_use`. Set
`purge_on_destroy = true` to delete those values with it (each gets a history row).

## Schema

### Arguments

- `key` (String, Required, forces replacement)
- `type` (String, Required): string, number, boolean, string_list, enum, enum_list, price_band, price_band_list, number_range, object_list, size_list, topic_matrix or timestamp. For a standard key, its built-in type.
- `allowed` (List of String, Optional): allowed values (enum, enum_list).
- `description` (String, Optional)
- `match` (String, JSON, Optional): binds the key to an item field so recommend can rank by it: `{field, mode}` with mode `lift`, `filter` or `exclude` (a `string_list` or `enum_list` key; `exclude` removes matching items with or without consent). `{field, effect}` with `exclude` or `boost` is accepted as `exclude` or `lift`.
- `label` (String, Optional): what the preference centre calls the key.
- `labels` (String, JSON, Optional): translations of the label, `{de = "..."}`.
- `display_group` (String, Optional): heading the preference centre lists the key under.
- `order` (Number, Optional): position within the group, default 0.
- `max_items` (Number, Optional): list types, 1 to 100.
- `fields` (String, JSON, Optional): `object_list` only, 1 to 20 field definitions.
- `infer` (String, Optional): `off` or `from_interest`; category, brand and size only.
- `min_score` (Number, Optional): with `infer`, the lowest interest score used.
- `purge_on_destroy` (Boolean, Optional): on destroy, also delete stored values, default false.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_preference_definition.this '<key>'
```
