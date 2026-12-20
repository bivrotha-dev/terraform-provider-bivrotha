---
page_title: "bivrotha_event_unit Resource - bivrotha"
subcategory: ""
description: |-
  A unit that is not an ISO 4217 currency (EV-54): points, credits, tokens, stablecoins. A schema field of type units, {amount, unit}, is rounded half to even to the unit's decimals and reported on its own line, never converted. An ISO 4217 code is refused (409 unit_is_currency), the decimals of a unit that events carry cannot change (409 unit_in_use) and an org has at most 50 units.
---

# bivrotha_event_unit (Resource)

A unit that is not an ISO 4217 currency (EV-54): points, credits, tokens, stablecoins. A schema field of type units, {amount, unit}, is rounded half to even to the unit's decimals and reported on its own line, never converted. An ISO 4217 code is refused (409 unit_is_currency), the decimals of a unit that events carry cannot change (409 unit_in_use) and an org has at most 50 units.

API: GET/PUT `/api/v1/events/units`, DELETE `/api/v1/events/units/{code}`.

## Example Usage

```terraform
resource "bivrotha_event_unit" "usdc" {
  code     = "USDC"
  decimals = 6
  kind     = "crypto"
}
```

## Schema

### Arguments

- `code` (String, Required, forces replacement) The unit's code, 2 to 12 upper case letters, digits or _, starting with a letter. Case does not matter.
- `decimals` (Number, Required) Decimals amounts are rounded to, 0 to 18.
- `kind` (String, Optional) crypto, points, credits or other. Default other.
- `label` (String, Optional) A name for the dashboard and reports.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_event_unit.this '<code>'
```
