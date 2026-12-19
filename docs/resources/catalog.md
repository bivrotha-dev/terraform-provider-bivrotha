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
  # your own item embeddings (MK-40): send them as `vector` on catalog items
  vector = jsonencode({ name = "embedding", dimensions = 512, metric = "cosine" })
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement)
- `description` (String, Optional)
- `vector` (String, Optional) Item vector space as JSON (use jsonencode): `{name, dimensions (8-1024), metric (cosine, dot or l2)}`. Changing it while items hold vectors is refused (409); clear them first with DELETE `/catalogs/vectors`.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_catalog.this '<name>'
```
