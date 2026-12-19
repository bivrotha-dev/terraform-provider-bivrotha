---
page_title: "bivrotha_consent_settings Resource - bivrotha"
subcategory: ""
description: |-
  Consent settings of one property (CON-2, CON-12, CS-30, CS-37): its whole region set, what a full withdrawal relayed by the consent platform does, and what a revoke does to stored events. Destroy clears the property's overrides so the org-wide rows apply, and resets both options to their defaults. Sensitive under an approval policy: set the provider's `approval_id` to an approved request (or use `bivrotha apply`).
---

# bivrotha_consent_settings (Resource)

Consent settings of one property (CON-2, CON-12, CS-30, CS-37): its whole region set, what a full withdrawal relayed by the consent platform does, and what a revoke does to stored events. Destroy clears the property's overrides so the org-wide rows apply, and resets both options to their defaults. Sensitive under an approval policy: set the provider's `approval_id` to an approved request (or use `bivrotha apply`).

API: GET/PUT `/api/v1/consent/settings`.

## Example Usage

```terraform
resource "bivrotha_consent_settings" "shop" {
  property_id = bivrotha_property.shop.id
  regions = jsonencode([
    { region = "EU", mode = "opt_in", defaultPurposes = [], honorGpc = true, honorDnt = false, verifyConsentRef = false, ageOfConsent = 16 },
    { region = "US-CA", mode = "opt_out", defaultPurposes = ["analytics"], honorGpc = true, honorDnt = false, verifyConsentRef = false },
  ])
  cmp_withdrawal = "revoke"                    # or "erase": a full withdrawal also erases the person
  on_revoke      = "strip_purpose"             # or "keep", "delete_if_no_purpose_left"
}
```

## Schema

### Arguments

- `property_id` (String, Required, forces replacement)
- `regions` (String (JSON), Required. Give every field of each region so it reads back equal.)
- `cmp_withdrawal` (String, Optional, default `revoke`) What a full withdrawal relayed by the consent platform does: `revoke` withdraws consent and what was derived from it; `erase` also tombstones the person and deletes the raw events. A change that denies only some purposes never erases.
- `on_revoke` (String, Optional, default `keep`) What a revoke that does not erase does to the raw events already stored: `keep` until retention, `strip_purpose` removes the revoked purposes from each event, `delete_if_no_purpose_left` also deletes, permanently, events left with no purpose.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_consent_settings.this '<property_id>'
```
