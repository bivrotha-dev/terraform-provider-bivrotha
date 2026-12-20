---
page_title: "bivrotha_group_token_policy Resource - bivrotha"
subcategory: ""
description: |-
  What a group-bound read token may see for this org.
---

# bivrotha_group_token_policy (Resource)

What a group-bound read token (the edge's `POST /v1/group-tokens`) may see for the org (one per org).
Everything is closed by default: tokens off, no traits, counts under `min_count` shown as a band
(`<10`), a one-hour lifetime ceiling. `revoked_before` set to a time revokes every token issued at or
before it. Destroy turns group tokens off and keeps the rest of the policy.

API: GET/PUT `/api/v1/group-tokens/policy`.

## Example Usage

```terraform
resource "bivrotha_group_token_policy" "sellers" {
  enabled             = true
  relationship_traits = ["tier", "note"]
  analytics_attrs     = ["brand"]
  min_count           = 10
  max_ttl_seconds     = 3600
}
```

## Schema

### Required

- `enabled` (Boolean) Servers may mint group tokens.

### Optional

- `analytics_attrs` (List of String) Event attributes a token's analytics may group or filter by.
- `group_traits` (List of String) Group traits a token may read.
- `max_ttl_seconds` (Number) The longest lifetime a token may be minted with (60 to 86400). Default 3600.
- `min_count` (Number) Counts under this are shown as a band, never as a value (1 to 1000). Default 10.
- `relationship_fields` (List of String) Parts of a relationship read a token may see (default: every event-derived field).
- `relationship_traits` (List of String) Relationship trait keys a token may read.
- `revoked_before` (String) RFC 3339 time: every token issued at or before it stops working. Empty keeps it unset.

### Read-Only

- `id` (String) The resource id.
