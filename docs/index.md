---
page_title: "Bivrotha Provider"
description: |-
  Manage Bivrotha workspace configuration (properties, sources, destinations, audiences, schemas, transformations, flags, predictions, journeys, identity rules, handoff, warehouse models, members, connector sources) as code.
---

# Bivrotha Provider

Manages the same resources as the `bivrotha apply` CLI through the Bivrotha management API (`/api/v1`).
Requests carry `Authorization: Bearer <token>` and are scoped to one organization.

## Example Usage

```terraform
terraform {
  required_providers {
    bivrotha = { source = "bivrotha/bivrotha" }
  }
}

# Or set BIVROTHA_API_URL, BIVROTHA_TOKEN and BIVROTHA_ORG (the same variables `bivrotha apply` reads; NET_* still work).
provider "bivrotha" {
  base_url = "https://app.bivrotha.com"
  org      = "00000000-0000-0000-0000-000000000000"
}
```

## Schema

### Optional

- `base_url` (String) Bivrotha app URL. Env: `BIVROTHA_API_URL` (`NET_API_URL` still works).
- `token` (String, Sensitive) API session token. Env: `BIVROTHA_TOKEN` (`BIVROTHA_API_TOKEN`, `NET_API_TOKEN` still work).
- `org` (String) Organization id (UUID). Env: `BIVROTHA_ORG` (`NET_ORG` still works).

- `confirm_environment` (String) Set to `prod` to allow flag writes to prod properties (sent as `x-confirm-environment`). Env: `BIVROTHA_CONFIRM_ENV`.
- `approval_id` (String) Id of an approved config approval (`bivrotha approval request`), sent as
  `x-config-approval` so writes to sensitive kinds (consent, destinations, connectors, users,
  handoff) pass an approval policy. Env: `BIVROTHA_CONFIG_APPROVAL`.
- `config_approval` (String) Alias of `approval_id`; used when `approval_id` is unset.

`base_url`, `token` and `org` are required, from the block or the environment.
