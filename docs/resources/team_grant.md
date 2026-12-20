---
page_title: "bivrotha_team_grant Resource - bivrotha"
subcategory: ""
description: |-
  A role a team holds (OP-27), optionally limited to one property and environment.
---

# bivrotha_team_grant (Resource)

A role a team holds (OP-27), optionally limited to one property and environment. Every person in the team holds it from their next request. The role is never owner, and the token that applies it must itself hold every permission of the role organization-wide. Every attribute forces replacement. A grant a SCIM group gets from being named after a role is not managed here.

API: GET/POST/DELETE `/api/v1/teams/{id}/grants`.

## Example Usage

```terraform
# The growth team may change development properties and only read production ones.
resource "bivrotha_team_grant" "growth_dev" {
  team_id     = bivrotha_team.growth.id
  role        = "developer"
  environment = "dev"
}

resource "bivrotha_team_grant" "growth_prod" {
  team_id     = bivrotha_team.growth.id
  role        = "viewer"
  environment = "prod"
}
```

## Schema

### Arguments

- `team_id` (String, Required) The team (see `bivrotha_team`). Changing it creates a new grant.
- `role` (String, Required) `admin`, `analyst`, `developer`, `approver`, `viewer`, `billing` or `custom:<name>`; never owner. Changing it creates a new grant.
- `property_id` (String, Optional) Limit the role to one property; unset = every property. Changing it creates a new grant.
- `environment` (String, Optional) Limit the role to properties of `dev`, `staging` or `prod`; unset = all. Changing it creates a new grant.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_team_grant.this '<teamId>/<grantId>'
```
