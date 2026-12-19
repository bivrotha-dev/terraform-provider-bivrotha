---
page_title: "bivrotha_service_account Resource - bivrotha"
subcategory: ""
description: |-
  A service account: a non-person member (CI, an integration) with any role but owner. Its access tokens are not managed here because they are shown once.
---

# bivrotha_service_account (Resource)

A service account: a non-person member (CI, an integration) with any role but owner. Its access tokens are not managed here because they are shown once; mint and revoke them with the CLI or the API (`POST` and `DELETE /service-accounts/{id}/tokens`). Destroy removes the service account together with its tokens.

API: GET/POST/PATCH/DELETE `/api/v1/service-accounts`.

## Example Usage

```terraform
resource "bivrotha_service_account" "ci" {
  name        = "ci-pipeline"
  role        = "developer"
  purposes    = ["analytics"]
  environment = "staging"
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement) Display name, fixed at creation.
- `role` (String, Required) `admin`, `analyst`, `developer`, `approver`, `viewer` or `custom:<name>`; never `owner`.
- `property_id` (String, Optional) Limit the role to one property.
- `environment` (String, Optional) Limit the role to `dev`, `staging` or `prod` properties.
- `purposes` (List of String, Optional) Limit the grant to these purposes (for example `analytics`).
- `collaboration_id` (String, Optional) Limit the grant to one data collaboration.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_service_account.ci '<service_account_id>'
```
