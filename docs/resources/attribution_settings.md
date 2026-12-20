---
page_title: "bivrotha_attribution_settings Resource - bivrotha"
subcategory: ""
description: |-
  How the org groups touches into channels and which parameters carry a referral code.
---

# bivrotha_attribution_settings (Resource)

How the org groups touches into channels and which parameters carry a referral code (AJ-98). `channel_rules` is an ordered JSON list (use `jsonencode`), first match wins: `[{channel, when: {source?, medium?, referrerHost? (suffix match), code? ("any" or a list)}}]`, at most 50. Rules apply when a report is read, so an edit changes history. `code_params` are the URL parameters and event attributes a referral code is read from, in order (default ref, referral_code, partner, via). There is one per org; destroy removes the rules and restores the default parameters. Needs `property.manage`.

API: GET/PUT `/api/v1/analytics/attribution/settings`.

## Example Usage

```terraform
# Touches from a chat community's domain report as "Community"; any touch that carries a referral code as "Partners".
resource "bivrotha_attribution_settings" "this" {
  channel_rules = jsonencode([
    { channel = "Community", when = { referrerHost = ["example-chat.com"] } },
    { channel = "Partners", when = { code = "any" } },
  ])
  code_params = ["ref", "referral_code", "partner", "via"]
}
```

## Schema

### Arguments

- `channel_rules` (String, Optional) JSON list (use `jsonencode`) of `{channel, when: {source, medium, referrerHost, code}}`; first match wins.
- `code_params` (List of String, Optional) Names a referral code is read from, in order; 1-10. Default ref, referral_code, partner, via.

### Read-Only

- `id` (String) Resource id: `attribution_settings`.

## Import

```shell
terraform import bivrotha_attribution_settings.this attribution_settings
```
