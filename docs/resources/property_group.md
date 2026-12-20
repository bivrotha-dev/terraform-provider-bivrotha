---
page_title: "bivrotha_property_group Resource - bivrotha"
subcategory: ""
description: |-
  A property group: a named label selector over the organisation's properties (for example brand=acme). Its members follow the properties' labels. A member, invitation, service account or SCIM mapping can be limited to the group, usage and alert channels can be split or filtered by it, and with isolate_profiles it is an identity space: the same person on two groups is two profiles. Changing isolation, or a selector that moves a property that already holds events, is refused (group_has_profiles).
---

# bivrotha_property_group (Resource)

A property group: a named label selector over the organisation's properties (for example brand=acme). Its members follow the properties' labels. A member, invitation, service account or SCIM mapping can be limited to the group, usage and alert channels can be split or filtered by it, and with isolate_profiles it is an identity space: the same person on two groups is two profiles. Changing isolation, or a selector that moves a property that already holds events, is refused (group_has_profiles).

API: GET/POST `/api/v1/property-groups`, PATCH/DELETE `/api/v1/property-groups/{id}`.

## Example Usage

```terraform
# Two brands of one organisation, each its own identity space: the same person on an acme property and on a
# zen property is two profiles, and a member limited to a group sees only its properties.
resource "bivrotha_property_group" "acme" {
  name             = "acme"
  selector         = "brand=acme"
  isolate_profiles = true
}

resource "bivrotha_property_group" "zen" {
  name             = "zen"
  selector         = "brand=zen"
  isolate_profiles = true
}
```

## Schema

### Arguments

- `name` (String, Required) Group name, unique in the organisation.
- `selector` (String, Required) Label selector over properties: key=value, key!=value, key, !key, joined with commas (and).
- `isolate_profiles` (Boolean, Optional, defaults to false) True makes the group's properties one identity space: its profiles are never merged with another group's and network linking is off for them.

### Read-Only

- `id` (String) Resource id.
- `identity_space` (String) The id of the identity space (the group's id) when isolate_profiles is true.

## Import

```shell
terraform import bivrotha_property_group.this '<group_id>'
```
