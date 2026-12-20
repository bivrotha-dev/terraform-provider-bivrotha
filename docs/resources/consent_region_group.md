---
page_title: "bivrotha_consent_region_group Resource - bivrotha"
subcategory: ""
description: |-
  One of the org's own consent region groups (CS-8).
---

# bivrotha_consent_region_group (Resource)

One of the org's own consent region groups (CS-8): a name a region policy row (`bivrotha_consent_settings`) may use as its region, for countries (`DE`), subdivisions (`CA-QC`) and built-in groups (`EEA`, `UK`) that share a policy. The built-in groups EU, EEA, UK and US_OPT_OUT_STATES cannot be managed. Destroy is refused (`409 group_in_use`) while a policy row names the group. Sensitive under an approval policy: prefer `bivrotha apply`, or set the provider's `approval_id`.

API: GET/PUT/DELETE `/api/v1/consent/region-groups`.

## Example Usage

```terraform
resource "bivrotha_consent_region_group" "nordics" {
  name        = "NORDICS"
  members     = ["DK", "FI", "NO", "SE"]
  description = "Countries that share one consent policy."
}
```

## Schema

### Arguments

- `name` (String, Required) Group name: 4 to 32 characters (A-Z, 0-9, _), starting with a letter. Changing it replaces the group.
- `members` (Set of String, Required) Countries (DE), subdivisions (CA-QC) and built-in group names (EEA, UK). Groups do not nest.
- `description` (String, Optional) Free text, up to 200 characters.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_consent_region_group.example NORDICS
```
