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
    # what GPC and DNT remove is per row; leave the keys out for the built-in three (advertising, clean_room, research)
    { region = "DE", mode = "opt_in", defaultPurposes = [], honorGpc = true, honorDnt = true, dntRemoves = ["analytics"], verifyConsentRef = false },
  ])
  cmp_withdrawal = "revoke"                    # or "erase": a full withdrawal also erases the person
  on_revoke      = "strip_purpose"             # or "keep", "delete_if_no_purpose_left"
}
```

## Schema

### Arguments

- `property_id` (String, Required, forces replacement)
- `regions` (String (JSON), Required. Give every field of each region so it reads back equal.) A JSON list of `{region, mode, defaultPurposes, honorGpc, honorDnt, gpcRemoves, dntRemoves, purposeBasis, verifyConsentRef}`. `gpcRemoves` and `dntRemoves` list the purposes a GPC or DNT signal removes where the row honours it; leave them out for the built-in three (`advertising`, `clean_room`, `research`) and do not list that exact set (the plan would keep showing a difference). `security` is refused (`security_is_necessary`). For a row for the US, a US subdivision or a group with US subdivisions, `gpcRemoves` must hold the built-in three and `honorGpc` must be `true`, unless you set `acknowledge`. `purposeBasis` is an object of purpose to `legitimate_interest` or `contract`, for `analytics`, `personalization`, `recommendations` and `measurement` only: an event for such a purpose is kept with no consent receipt unless the person denied it. Leave it out for consent everywhere; `advertising`, `research`, `clean_room` and `messaging` are refused (`basis_requires_consent`). You, as the controller, own the lawful-basis assessment.
- `acknowledge` (List of String, Optional, write-only) Guard rails you accept, for example `["gpc_below_required"]`: needed to save a US row that honours GPC for fewer purposes than the built-in three, or not at all. Sent with every write; never read back.
- `cmp_withdrawal` (String, Optional, default `revoke`) What a full withdrawal relayed by the consent platform does: `revoke` withdraws consent and what was derived from it; `erase` also tombstones the person and deletes the raw events. A change that denies only some purposes never erases.
- `on_revoke` (String, Optional, default `keep`) What a revoke that does not erase does to the raw events already stored: `keep` until retention, `strip_purpose` removes the revoked purposes from each event, `delete_if_no_purpose_left` also deletes, permanently, events left with no purpose.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_consent_settings.this '<property_id>'
```
