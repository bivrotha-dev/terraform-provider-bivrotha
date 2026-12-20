---
page_title: "bivrotha_billing_identity Resource - bivrotha"
subcategory: ""
description: |-
  Links this org to the org that pays for it (OP-101).
---

# bivrotha_billing_identity (Resource)

Links this org to the org that pays for it (OP-101): the two form an org group, the payer is the parent and this org its child. The child uses the payer's plan and its use is pooled into the payer's quotas and invoice. `quota_caps` is a JSON map of meter to the most this org may use in a month inside the pool, `jsonencode({accepted_events = 1000})`: past it this org alone answers 429 `quota_exceeded` with scope `org_sub_limit`. There is one per org; destroy unlinks it (it pays for itself again). 409 `billing_link_chain`, `billing_link_self` or `billing_link_has_dependents` when the link is not allowed. Needs `billing.manage` here and `org.manage` on the payer.

API: GET/PUT/DELETE `/api/v1/billing/identity`.

## Example Usage

```terraform
# This org pays through another org (its parent in an org group), and may use at most 1,000
# accepted events a month of the pool it shares.
resource "bivrotha_billing_identity" "this" {
  billing_org_id = "0b9f3c1e-5d2a-4a57-9a43-1c6f0e8d7b21"
  quota_caps     = jsonencode({ accepted_events = 1000 })
}
```

## Schema

### Arguments

- `billing_org_id` (String, Required) The org that pays for this one.
- `platform` (String, Optional) Slug of the linked platform whose account this is.
- `external_ref` (String, Optional) The billing account's id on that platform.
- `quota_caps` (String, Optional) JSON map (`jsonencode`) of meter to this org's own monthly cap inside the group's pool. Unset is no caps.

### Read-Only

- `id` (String) Resource id: `billing_identity`.

## Import

```shell
terraform import bivrotha_billing_identity.this billing_identity
```
