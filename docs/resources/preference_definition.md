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
```

## Schema

### Arguments

- `key` (String, Required, forces replacement)
- `type` (String, Required)
- `allowed` (List of String, Optional)
- `description` (String, Optional)

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_preference_definition.this '<key>'
```
