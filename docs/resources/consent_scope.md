---
page_title: "bivrotha_consent_scope Resource - bivrotha"
subcategory: ""
---

# bivrotha_consent_scope (Resource)

Where an answer holds when a consent write names no scope (CS-13): property (the property it was written on) or org (every property of the org). One per org. Sensitive under an approval policy: prefer `bivrotha apply`, or set the provider's approval_id. Destroy leaves it in place (a write that names no scope would change meaning).
API: GET/PUT `/api/v1/consent/settings`.

Import with the fixed id `consent_scope`.

## Example Usage

```terraform
resource "bivrotha_consent_scope" "this" {
  default_scope = "property"
}
```

## Schema

- `default_scope` (String, required) property or org. New orgs start on property; orgs that existed before the setting stay on org.
