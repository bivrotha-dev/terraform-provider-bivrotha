---
page_title: "bivrotha_catalog Resource - bivrotha"
subcategory: ""
description: |-
  A named recommendation catalog (REC-4). Destroy deletes it with its items and feeds.
---

# bivrotha_catalog (Resource)

A named recommendation catalog (REC-4). Destroy deletes it with its items and feeds.

API: GET/PUT/DELETE `/api/v1/catalogs`.

## Example Usage

```terraform
resource "bivrotha_catalog" "shop" {
  name        = "shop"
  description = "Products for recommendations"
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement)
- `description` (String, Optional)

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_catalog.this '<name>'
```
