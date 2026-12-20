---
page_title: "bivrotha_computed_trait_set Resource - bivrotha"
subcategory: ""
description: |-
  An installable set of computed traits (MK-92): listing_priors or conversation_signals. Applying installs the set (POST /computed-traits/sets/{name}) so every profile returns its traits under `computed`; with merge (the default) a trait the org already has keeps its definition. Destroying the resource removes nothing.
---

# bivrotha_computed_trait_set (Resource)

An installable set of computed traits (MK-92): listing_priors or conversation_signals. Applying installs the set (POST /computed-traits/sets/{name}) so every profile returns its traits under `computed`; with merge (the default) a trait the org already has keeps its definition. Destroying the resource removes nothing.

API: GET `/api/v1/computed-traits/sets`, POST `/api/v1/computed-traits/sets/{name}`.

## Example Usage

```terraform
# Installs the twelve listing_priors traits (what a seller usually lists, at what price, and what
# buyers accept). Traits the org already has keep their definition (merge defaults to true).
resource "bivrotha_computed_trait_set" "listing_priors" {
  name = "listing_priors"
}

# Pin a version, and write every trait as the set defines it.
resource "bivrotha_computed_trait_set" "conversation_signals" {
  name    = "conversation_signals"
  version = 1
  merge   = false
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement) Set name: listing_priors or conversation_signals.
- `merge` (Boolean, Optional) Keep traits the org already has as they are (default true); false writes every trait as the set defines it.
- `version` (Number, Optional) The set version; default the newest.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_computed_trait_set.this '<name>'
```
