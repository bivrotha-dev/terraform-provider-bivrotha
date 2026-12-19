---
page_title: "bivrotha_member Resource - bivrotha"
subcategory: ""
description: |-
  A member's role grant, org-wide or for one property. The management API has no route to remove a member yet, so destroy leaves the grant in place and shows a warning.
---

# bivrotha_member (Resource)

A member's role grant, org-wide or for one property. The management API has no route to remove a member yet, so destroy leaves the grant in place and shows a warning.

API: GET/POST `/api/v1/users`.

## Example Usage

```terraform
resource "bivrotha_member" "reviewer" {
  email = "reviewer@example.com"
  role  = "approver"
}
```

## Schema

### Arguments

- `email` (String, Required, forces replacement)
- `role` (String, Required) `owner`, `admin`, `analyst`, `developer`, `approver`, `viewer` or `billing`.
- `property_id` (String, Optional, forces replacement)
- `environment` (String, Optional) `dev`, `staging` or `prod`.
- `purposes` (List of String, Optional) Limit the grant to these purposes (for example `analytics`); it then reaches only resources that declare a purpose.
- `collaboration_id` (String, Optional) Limit the grant to one data collaboration.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_member.this '<email>/<property_id or *>'
```
