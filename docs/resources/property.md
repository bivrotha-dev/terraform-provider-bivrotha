---
page_title: "bivrotha_property Resource - bivrotha"
subcategory: ""
description: |-
  A property (site or app). `niche_node`, `sharing_mode`, `environment` and `timezone` update in place. `terraform destroy` fails (409) while unrevoked API keys still point at the property.
---

# bivrotha_property (Resource)

A property (site or app). `niche_node`, `sharing_mode`, `environment` and `timezone` update in place. `terraform destroy` fails (409) while unrevoked API keys still point at the property.

API: POST/GET `/api/v1/properties`.

## Example Usage

```terraform
resource "bivrotha_property" "web" {
  niche_node           = "commerce.fashion"
  secondary_niche_node = "commerce.beauty"
  sharing_mode         = "private"
  environment          = "prod"
  timezone             = "America/Los_Angeles"
}
```

## Schema

### Arguments

- `niche_node` (String, Optional, forces replacement) Taxonomy node id (`GET /api/v1/network/taxonomy`), e.g. `commerce.fashion`.
- `secondary_niche_node` (String, Optional, updates in place) A second taxonomy node for a property that spans two niches; network block lists match a property by either niche.
- `sharing_mode` (String, Optional, forces replacement) `private` (default), `network` or `collab`.
- `environment` (String, Optional, forces replacement) `dev`, `staging` or `prod` (default).
- `test_mode` (Boolean, Optional, updates in place) `false` by default. When `true`, every call to the
  property, its public key included, is a test call: the edge validates and answers as usual but keeps
  test events out of profiles, audiences, destinations, billing and the network. See
  [Test mode and sandboxes](https://bivrotha.com/docs/guides/test-mode).
- `timezone` (String, Optional, updates in place) IANA time zone, for example `America/Los_Angeles`, that defines the
  property's day: daily event budgets reset at its local midnight and analytics days start there. Default `UTC`.
  Billing months and quotas stay UTC.
- `trusted_proxies` (List of String, Optional, updates in place) Egress IPs or CIDRs of your own
  first-party proxy (up to 20); the edge reads the visitor's address from its `X-Forwarded-For`.
- `guest_retention_days` (Number, Optional, updates in place) Days an anonymous (guest) profile of the
  property is kept after its last event, 1 to 395. Above 30 only while the visitor's consent receipt is
  live; it cannot exceed the organization's event retention. Left out, the organization default (30)
  applies; removing it clears the setting.
- `interest_attributes` (String, Optional, updates in place) JSON list of the event attributes that
  become this property's private interests, `[{"attribute": "era"}, {"attribute": "price", "bands": [25, 75]}]`
  (at most 12; use `jsonencode`). Left out, the organization's list (`bivrotha_interest_settings`; default
  category and brand) applies; removing it hands the property back to it. `size` and sensitive terms are refused.

### Read-Only

- `id` (String) Property id.
- `org_id` (String) Owning organization.
- `public_key` (String)
- `domains` (List of String) Verified domains.
- `created_at` (String)
- `dashboard_url` (String) Absolute dashboard URL of this resource. Read-only.

## Public listing

A property with `sharing_mode` `network` or `collab` and `environment` `prod` is listed publicly with its
verified domains and niche. Dev and staging properties are never listed. Changing `sharing_mode` through
the API answers with `effect`, the sentences that say what the mode makes visible. `networkSample`
(dev and staging only) is set through the API or the CLI, not this resource.

## Import

Import by the property id:

```shell
terraform import bivrotha_property.example <id>
```
