---
page_title: "bivrotha_org_policy Resource - bivrotha"
subcategory: ""
---

# bivrotha_org_policy (Resource)

The org's sign-in and credential policy (one per org): require a second factor, the longest dashboard session and its idle limit, the longest life of keys and tokens, the allowed source addresses, and whether people signed in through the identity provider may create tokens. Destroy leaves it in place (clearing it would lift every rule at once).
API: GET/PUT `/api/v1/security-policy`. Requiring SSO is a field of `/api/v1/sso`, and who may ask for staff access is `support_access` of `bivrotha_org`.

Import with the fixed id `org_policy`.

## Example Usage

```terraform
resource "bivrotha_org_policy" "this" {
  require_mfa          = true
  session_max_hours    = 8
  session_idle_minutes = 30
  allowed_ips          = ["198.51.100.0/24"]
}
```

## Schema

- `require_mfa` (Boolean) Dashboard sessions opened with a password need a second factor (401 mfa_required until they have one). Default false.
- `session_max_hours` (Number) A dashboard session older than this many hours (1 to 168) is refused; unset keeps the 7-day default.
- `session_idle_minutes` (Number) A dashboard session unused for this many minutes (5 to 1440) is refused; unset means no idle limit.
- `max_key_lifetime_days` (Number) Longest life of an API key, in days (1 to 365); unset means no org limit.
- `max_token_lifetime_days` (Number) Longest life of personal, service-account, agent and SCIM tokens, in days (1 to 365); unset means no org limit.
- `allowed_ips` (List of String) Addresses (IPv4, IPv6 or CIDR, at most 50) that may use a credential or the dashboard for this org; empty means anywhere.
- `sso_token_policy` (String) allow or deny: whether people signed in through the identity provider may create tokens. Default `allow`.
