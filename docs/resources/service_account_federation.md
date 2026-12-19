---
page_title: "bivrotha_service_account_federation Resource - bivrotha"
subcategory: ""
description: |-
  An identity a service account trusts: a token from an OpenID issuer, for an audience and a subject matching a pattern, is exchanged for a short-lived token of the service account. A pipeline then holds no stored secret.
---

# bivrotha_service_account_federation (Resource)

An identity a service account trusts: a token from an OpenID issuer, for an audience and a subject matching a pattern, is exchanged for a short-lived token of the service account. A pipeline then holds no stored secret. Every attribute forces replacement.

API: GET/POST `/api/v1/service-accounts/{id}/federations`, DELETE `/api/v1/service-accounts/{id}/federations/{federationId}`.

## Example Usage

```terraform
resource "bivrotha_service_account_federation" "ci" {
  service_account_id = "00000000-0000-0000-0000-000000000000"
  issuer             = "https://token.actions.githubusercontent.com"
  audience           = "bivrotha"
  subject_pattern    = "repo:acme/web:ref:refs/heads/main"
  claim_conditions   = jsonencode({ environment = "production" })
  max_ttl_seconds    = 600
}
```

## Schema

### Arguments

- `service_account_id` (String, Required, forces replacement) The service account (see `bivrotha service-accounts list`).
- `issuer` (String, Required, forces replacement) The token issuer, an https URL; matched exactly against the token's `iss`.
- `audience` (String, Required, forces replacement) The audience the token is requested for; must be among the token's `aud`.
- `subject_pattern` (String, Required, forces replacement) Glob over the token's `sub`: `*` matches any run of characters, `?` one.
- `claim_conditions` (String, Optional, forces replacement) JSON object (use `jsonencode`): claims of the token that must equal these values.
- `max_ttl_seconds` (Number, Optional, forces replacement) Lifetime of the exchanged token, 60 to 3600 seconds. Default `900`.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_service_account_federation.this '<service_account_id>/<federation_id>'
```
