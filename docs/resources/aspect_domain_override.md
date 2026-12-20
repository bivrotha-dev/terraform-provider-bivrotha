---
page_title: "bivrotha_aspect_domain_override Resource - bivrotha"
subcategory: ""
description: |-
  This org's setting for a whole aspect domain.
---

# bivrotha_aspect_domain_override (Resource)

This org's setting for a whole aspect domain: switch the domain off, set the purposes of every aspect of it
that has no override of its own, or open a restricted domain (`risk_fraud`, `trust_safety`) to
personalisation as its controller. A restricted domain is kept for security and analytics. `personalization`
lets it enter lookalike vectors and affinities; `purposes` must also list `personalization_site` for
audiences, journeys, predictions and flags to read it for personalisation. The whole setting is replaced on
each apply. Destroy removes it: the standard purposes apply again.

API: PUT/DELETE `/api/v1/aspects/domains/{domain}/override`, read via GET `/api/v1/aspects/domains` (`override: null` = no setting).

Import with the domain, e.g. `terraform import bivrotha_aspect_domain_override.risk_fraud risk_fraud`.

## Example Usage

```terraform
resource "bivrotha_aspect_domain_override" "risk_fraud" {
  domain          = "risk_fraud"
  purposes        = ["security", "analytics", "personalization_site"]
  personalization = true
}

resource "bivrotha_aspect_domain_override" "no_astrology" {
  domain   = "astrology_spirituality"
  disabled = true
}
```

## Schema

- `domain` (String, Required) The aspect domain, e.g. `risk_fraud`. Changing it recreates the setting.
- `disabled` (Boolean) Turn the whole domain off for this org: no aspect of it is read from events, stored or computed. Default false.
- `purposes` (List of String) Purposes of every aspect of the domain without an override of its own. Unset = the standard ones. An aspect that needs explicit consent keeps only `security` and `personalization_site`.
- `personalization` (Boolean) `true` lets a restricted domain enter lookalike vectors, aspect affinities and propagation. Default false.
- `updated_at` (String, Read-only) When the setting last changed.
- `id` (String, Read-only) The domain.
