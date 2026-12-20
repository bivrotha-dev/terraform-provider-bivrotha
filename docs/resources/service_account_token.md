---
page_title: "bivrotha_service_account_token Resource - bivrotha"
subcategory: ""
description: |-
  An access token of a service account (a CI job, an integration). The token is shown once by the API and is kept in the state as a sensitive value.
---

# bivrotha_service_account_token (Resource)

An access token of a service account (a CI job, an integration). The token is shown once by the API and is kept in the state as a sensitive value. With `rotate_before_days` the next plan after that point replaces it: the old token is dropped from the state but keeps working until its own expiry (at most `rotate_before_days` more days), so consumers can switch over; revoke it earlier with `bivrotha service-accounts revoke-token`. Every attribute except `rotate_before_days` forces replacement.

API: GET/POST `/api/v1/service-accounts/{id}/tokens`, DELETE `/api/v1/service-accounts/{id}/tokens/{tokenId}`.

## Example Usage

```terraform
resource "bivrotha_service_account_token" "deploy" {
  service_account_id = bivrotha_service_account.ci.id
  name               = "deploy"
  expires_in_days    = 90
  scopes             = ["keys:read", "properties:read"]
  allowed_ips        = ["203.0.113.0/24"]

  # Replace the token on the first plan within 14 days of its expiry.
  rotate_before_days = 14
}

output "deploy_token" {
  value     = bivrotha_service_account_token.deploy.token
  sensitive = true
}
```

## Schema

### Arguments

- `service_account_id` (String, Required, forces replacement) The service account (see `bivrotha service-accounts list`).
- `name` (String, Required, forces replacement) Name of the token, shown in the token list and the audit log.
- `expires_in_days` (Number, Optional, forces replacement) Days until the token expires, 1 to 365; at most the organization's `maxTokenLifetimeDays`. Default `90`.
- `scopes` (List of String, Optional, forces replacement) Resource scopes (`<resource>:read|write`, `*:read` or `*:write`). Omitted: `*:write`, or `*:read` when `read_only`.
- `read_only` (Boolean, Optional, forces replacement) The token may only call GET endpoints. Default `false`.
- `allowed_ips` (List of String, Optional, forces replacement) IP addresses or CIDR ranges the token may be used from (at most 50); empty = anywhere. From any other address every call answers 403 `ip_not_allowed`.
- `rotate_before_days` (Number, Optional) When the token has this many days or fewer left, the next plan replaces it with a new one. Unset: the token is never replaced before it expires.

### Read-Only

- `id` (String) Resource id.
- `token` (String, Sensitive) The token, shown once at creation.
- `expires_at` (String) When the token stops working (RFC 3339).

## Import

```shell
# The token itself is shown once and cannot be imported; an imported resource has no `token` value.
terraform import bivrotha_service_account_token.this '<service_account_id>/<token_id>'
```
