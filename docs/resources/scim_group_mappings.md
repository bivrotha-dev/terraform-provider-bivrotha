---
page_title: "bivrotha_scim_group_mappings Resource - bivrotha"
subcategory: ""
description: |-
  The org's SCIM group to role mappings (one per org). The list replaces every stored mapping and is re-applied to the SCIM users.
---

# bivrotha_scim_group_mappings (Resource)

The org's SCIM group to role mappings (one per org): each IdP group name maps to a role, optionally at one property and environment. The list replaces every stored mapping and is re-applied to the SCIM users. Destroy leaves the mappings as they are: clearing them would change every provisioned user's role.

API: GET/PUT `/api/v1/scim/group-mappings`.

## Example Usage

```terraform
resource "bivrotha_scim_group_mappings" "this" {
  group_mappings = jsonencode([
    { group = "Engineering", role = "developer" },
    { group = "Data", role = "analyst", environment = "prod" },
  ])
}
```

## Schema

### Arguments

- `group_mappings` (String, Required) JSON list of `{group, role, propertyId, environment}` (use `jsonencode`). `role` is a built-in role other than `owner`, or `custom:<name>`.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_scim_group_mappings.this 'scim_group_mappings'
```
