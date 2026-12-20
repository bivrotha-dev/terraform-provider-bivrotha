---
page_title: "bivrotha_completeness_set Resource - bivrotha"
subcategory: ""
description: |-
  A completeness set (PF-120): the share, 0 to 1, of a list of aspects a person has an answer for (a value, or marked unknown), returned in the profile's completeness section and usable in audiences as a computed trait.
---

# bivrotha_completeness_set (Resource)

A completeness set (PF-120): the share, 0 to 1, of a list of aspects a person has an answer for (a value, or marked unknown), returned in the profile's completeness section and usable in audiences as a computed trait.

API: GET/PUT/DELETE `/api/v1/computed-traits` (a computed trait with `agg` `completeness`).

## Example Usage

```terraform
resource "bivrotha_completeness_set" "sizing" {
  name    = "sizing"
  aspects = ["apparel.top_size_alpha", "apparel.jeans_waist", "footwear.shoe_size"]
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement) Set name (^[a-z][a-z0-9_]{0,63}$).
- `aspects` (List of String, Required) Aspect keys the set scores, 1 to 50 (for example apparel.top_size_alpha).

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_completeness_set.this '<name>'
```
