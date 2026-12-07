---
page_title: "Bivrotha Provider"
description: |-
  Manage Bivrotha workspace configuration (properties, sources, destinations, audiences, schemas, transformations) as code.
---

# Bivrotha Provider

Manages the same resources as the `net apply` CLI through the Bivrotha management API (`/api/v1`).
Requests carry `Authorization: Bearer <token>` and are scoped to one organization.

## Example Usage

```terraform
terraform {
  required_providers {
    bivrotha = { source = "bivrotha/bivrotha" }
  }
}

# Or set NET_API_URL, NET_API_TOKEN and NET_ORG (the same variables `net apply` reads).
provider "bivrotha" {
  base_url = "https://app.bivrotha.com"
  org      = "00000000-0000-0000-0000-000000000000"
}
```

## Schema

### Optional

- `base_url` (String) Bivrotha app URL. Env: `NET_API_URL`.
- `token` (String, Sensitive) API session token. Env: `NET_API_TOKEN`.
- `org` (String) Organization id (UUID). Env: `NET_ORG`.

All three are required, from the block or the environment.
