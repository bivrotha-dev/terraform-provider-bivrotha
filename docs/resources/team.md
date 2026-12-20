---
page_title: "bivrotha_team Resource - bivrotha"
subcategory: ""
description: |-
  A team (OP-27): a named group of people who hold roles together, usable without an identity provider.
---

# bivrotha_team (Resource)

A team (OP-27): a named group of people who hold roles together, usable without an identity provider. Give it roles with `bivrotha_team_grant`: every person in the team holds them, in addition to what they hold directly, from their next request, and loses them when they leave the team or the grant is removed. A team is also the value of an `owner-team` label. A team the identity provider pushes (SCIM) cannot be created, renamed or given people here; manage only its grants. Deleting a team that owns resources fails with `team_in_use` until those are given to another team.

API: GET/POST/PATCH/DELETE `/api/v1/teams`.

## Example Usage

```terraform
# People who hold roles together; give the team roles with bivrotha_team_grant.
resource "bivrotha_team" "growth" {
  name        = "growth"
  description = "Growth marketing and analytics"
  member_user_ids = [
    "5b0f3d8e-2a4c-4f7e-9d1b-6c3a8e1f2b40",
  ]
}
```

## Schema

### Arguments

- `name` (String, Required) Unique in the organization without regard to case; also the value of `owner-team` labels. Renaming moves the labels along.
- `description` (String, Optional) What the team is for.
- `member_user_ids` (List of String, Optional) Ids of the people in the team; each must already be a member of the organization. Leave unset to manage the people elsewhere.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_team.this '<teamId>'
```
