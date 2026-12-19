---
page_title: "bivrotha_interest_alias Resource - bivrotha"
subcategory: ""
description: |-
  Spellings of one interest value folded onto a canonical value.
---

# bivrotha_interest_alias (Resource)

Spellings of one interest value folded onto a canonical value for a kind (`brand`, `category`, `size` or an
item attribute name), so "Nike SB" and "NIKE inc." build one `private/brand/nike` interest. Write values in
their normalised form (lower-case, no punctuation, single spaces): the API normalises them, and a different
spelling in the configuration shows as a change. Aliases do not chain: a spelling that is already a canonical
value is re-pointed with its aliases, and a canonical value that is itself an alias stands for what it points at (422 `alias_cycle`
only when a value would point at itself). Up to 20,000 aliases per org.

New events use an alias at once. Profiles stored earlier follow after `bivrotha interests aliases apply`
(POST `/api/v1/interests/aliases/apply`). Destroy stops folding every spelling of the resource.

API: PUT/DELETE `/api/v1/interests/aliases`, read via GET `/api/v1/interests/aliases`.

Import with `<kind>/<canonical>`, e.g. `terraform import bivrotha_interest_alias.nike brand/nike`.

## Example Usage

```terraform
resource "bivrotha_interest_alias" "nike" {
  kind      = "brand"
  canonical = "nike"
  aliases   = ["nike sb", "nike inc"]
}

resource "bivrotha_interest_alias" "sneakers" {
  kind      = "category"
  canonical = "shoes"
  aliases   = ["footwear", "sneakers"]
}
```

## Schema

- `kind` (String, Required) `brand`, `category`, `size` or an item attribute name. Changing it recreates the resource.
- `canonical` (String, Required) The canonical value every spelling folds onto. Changing it recreates the resource.
- `aliases` (List of String, Required) The spellings that fold onto the canonical value (1 to 200). Removing one stops folding it.
- `id` (String, Read-only) `<kind>/<canonical>`.
