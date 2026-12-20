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
- `lock` (Boolean) Whether the resources this provider manages are locked against edits in the dashboard
  (`409 managed_by_code`). Default `true`. Env: `BIVROTHA_LOCK`.
- `source` (String) Label recorded for the resources in `/config/state` and shown as "managed by"; the part
  before `:` names the tool (`terraform` or `pulumi`). Default `terraform` (the Pulumi package sets `pulumi`).
  Env: `BIVROTHA_SOURCE`.

## The config safety net

After it writes a resource, the provider registers it in the org's config state (`PUT /api/v1/config/state`,
with `source = terraform`) and removes the row when the resource is destroyed. The resources the dashboard,
the API and the audit log treat as managed by code are the ones in that table, so for a Terraform resource:

- a dashboard edit is refused with `409 managed_by_code` (when `lock` is `true`), and the page says
  "Managed by Terraform" and to change it in your Terraform code;
- approvals and the approval policy apply to the writes, and an edit made outside Terraform is listed by
  `bivrotha drift` (the provider sends `x-config-apply`, so its own writes are not marked);
- a token policy of `applier_only` accepts writes of a locked resource only from the service account that
  applied it: run Terraform with that account's token.

Only resources that have a config-file kind are registered ([config coverage](https://bivrotha.com/docs/reference/config-coverage)).
An older server without `/config/state` is not an error: nothing is registered. `terraform import` and
refresh register nothing; the next apply that changes the resource does.

`base_url`, `token` and `org` are required, from the block or the environment.
