---
page_title: "bivrotha_catalog_synonyms Resource - bivrotha"
subcategory: ""
description: |-
  One synonym of the organisation's catalogs (RC-41): when an item's title, category, brand or attribute holds every word of the term, the words of its expansions count too when the item is mapped. Expansions do not chain. Destroy deletes the synonym.
---

# bivrotha_catalog_synonyms (Resource)

One synonym of the organisation's catalogs (RC-41): when an item's title, category, brand or attribute holds every word of the term, the words of its expansions count too when the item is mapped. Expansions do not chain. Destroy deletes the synonym.

API: GET/PUT `/api/v1/catalogs/synonyms`.

## Example Usage

```terraform
resource "bivrotha_catalog_synonyms" "tcg" {
  term       = "tcg"
  expands_to = ["trading card game"]
}
```

## Schema

### Arguments

- `term` (String, Required, forces replacement) The term, in lower case, 1-64 characters.
- `expands_to` (List of String, Required) 1-10 terms of 1-64 characters each.

### Read-Only

- `id` (String) Resource id (the term).

## Import

```shell
terraform import bivrotha_catalog_synonyms.this 'tcg'
```
