---
page_title: "bivrotha_identity_kind Resource - bivrotha"
subcategory: ""
description: |-
  One of your own identifier kinds (MK-56), such as member_id. Events carry it in subject.identifiers; it applies to later events only. Deleting it is refused while ids of the kind are stored.
---

# bivrotha_identity_kind (Resource)

One of your own identifier kinds (MK-56), such as member_id. Events carry it in subject.identifiers; it applies to later events only. Deleting it is refused while ids of the kind are stored.

API: GET/PUT/DELETE `/api/v1/identity/kinds`.

## Example Usage

```terraform
resource "bivrotha_identity_kind" "member" {
  name          = "member_id"
  label         = "Membership number"
  may_merge     = true
  verified_only = true
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement) Lower-case kind name, 32 characters at most. Built-in kind names are reserved.
- `label` (String, Optional)
- `may_merge` (Boolean, Optional) Two profiles holding the same id may merge (the identity rules must list external_id). Default false.
- `verified_only` (Boolean, Optional) Only a value sent with verified: true may merge profiles. Default true.
- `limit_per_profile` (Number, Optional) Most ids of this kind on one profile.
- `normalize` (String, Optional) exact, lower or digits. Default exact.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_identity_kind.this '<name>'
```
