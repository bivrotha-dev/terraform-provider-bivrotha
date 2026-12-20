---
page_title: "bivrotha_risk_flag_key Resource - bivrotha"
subcategory: ""
description: |-
  A risk flag key (MK-102): whether its observed entries are hidden from audiences, journeys and predictions until a risk_flag_corroborated event confirms one. A key the organization never lists is inert. Deleting it makes the key inert again; entries already on profiles stay.
---

# bivrotha_risk_flag_key (Resource)

A risk flag key (MK-102): whether its observed entries are hidden from audiences, journeys and predictions until a risk_flag_corroborated event confirms one. A key the organization never lists is inert. Deleting it makes the key inert again; entries already on profiles stay.

API: GET/PUT/DELETE `/api/v1/profiles/flag-keys`.

## Example Usage

```terraform
resource "bivrotha_risk_flag_key" "third_party_fulfilment" {
  key         = "third_party_fulfilment"
  inert       = true
  description = "A seller fulfils through a third party; counts only once corroborated."
}
```

## Schema

### Arguments

- `key` (String, Required, forces replacement) Lower-case letters, digits and _, starting with a letter; 64 characters at most.
- `inert` (Boolean, Optional) true: observed entries are kept on the profile but not read by audiences until corroborated. false: the first signal counts. Default true.
- `description` (String, Optional) What the key means, up to 500 characters.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_risk_flag_key.this '<key>'
```
