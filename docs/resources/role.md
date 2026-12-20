---
page_title: "bivrotha_role Resource - bivrotha"
subcategory: ""
description: |-
  A custom role (CS-51): a named set of permissions a member or service account can hold as `custom:<name>`. Sensitive (DX-68): an approval is needed when the org gates roles. Destroy deletes the role; the API refuses while it is assigned.
---

# bivrotha_role (Resource)

A custom role (CS-51): a named set of permissions a member or service account can hold as `custom:<name>`. Sensitive (DX-68): an approval is needed when the org gates roles. Destroy deletes the role; the API refuses while it is assigned.

API: GET/POST/DELETE `/api/v1/roles`.

## Example Usage

```terraform
resource "bivrotha_role" "auditor" {
  name        = "auditor"
  description = "Reads data and the audit log"
  permissions = ["data.read", "audit.read"]
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement) Role name; members hold it as `custom:<name>`. Changing it recreates the role.
- `description` (String, Optional) Free text.
- `permissions` (List of strings, Required) Permission names (e.g. `data.read`).

### Read-Only

- `id` (String) Resource id.


## Import

```shell
terraform import bivrotha_role.this '<role name>'
```
