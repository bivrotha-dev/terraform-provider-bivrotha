---
page_title: "bivrotha_org Resource - bivrotha"
subcategory: ""
---

# bivrotha_org (Resource)

The org's settings kept as code: whether Bivrotha staff may ask for access to it (support access), and who Bivrotha emails about it (notice contacts). technical: deprecations, incidents, key expiry; billing: quota warnings and invoices; security: incidents and breaches; privacy: breaches, sub-processor changes, DPA updates. Up to 10 addresses each; a category left out is empty and goes to the org owners. Applying sets (and so confirms) the contacts. Destroy leaves the org and its notice contacts as they are.
API: GET/PATCH `/api/v1/orgs/{id}` (`contacts`, `supportAccess`).

Import with the fixed id `org`.

## Example Usage

```terraform
resource "bivrotha_org" "this" {
  support_access     = "on_approval"
  technical_contacts = ["oncall@example.com"]
  billing_contacts   = ["finance@example.com"]
  security_contacts  = ["security@example.com"]
}
```

## Schema

- `reporting_currency` (String) EV-52: the ISO 4217 currency events are also stored and reported in (revenue totals, lifetime value, lookalike seeds). A code with no daily rate is refused (unknown_currency). Left out, none is set.
- `support_access` (String) Whether Bivrotha staff may ask for access to this org: allowed (a time-boxed grant is active at once), on_approval (an owner approves each grant; the default) or never. A break-glass grant approved by two operators works under every setting and is always flagged. Every request and use is in the audit log as operator.*.
- `technical_contacts` (List of String) Deprecations, incidents, API key expiry and index status (up to 10 emails).
- `billing_contacts` (List of String) Quota warnings at 80, 95 and 100 percent, and invoices (up to 10 emails).
- `security_contacts` (List of String) Security incidents and breach notices (up to 10 emails).
- `privacy_contacts` (List of String) Breach notices, sub-processor changes and DPA updates (up to 10 emails).
