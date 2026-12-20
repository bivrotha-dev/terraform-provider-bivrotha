---
page_title: "bivrotha_member Resource - bivrotha"
subcategory: ""
description: |-
  A member's role grant, org-wide or for one property. Destroy removes the person from the organization (the API answers 200 with a summary of the tokens, approvals and work it settled; older servers answer 204) and is refused while the person holds other grants there, because the API removes a member with all of them.
---

# bivrotha_member (Resource)

A member's role grant, org-wide or for one property. Destroy removes the person from the organization (the API answers 200 with a summary of the tokens, approvals and work it settled; older servers answer 204) and is refused while the person holds other grants there, because the API removes a member with all of them.

API: GET/POST `/api/v1/users`, DELETE `/api/v1/users/{id}`.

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
- `include_child_orgs` (Boolean, Optional) On a parent org (OP-101): the grant also applies in every child org of its billing group, now and for children linked later. Whole-org grants only.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_member.this '<email>/<property_id or *>'
```
