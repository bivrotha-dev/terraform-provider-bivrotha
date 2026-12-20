---
page_title: "bivrotha_sender_domain Resource - bivrotha"
subcategory: ""
description: |-
  A domain the org's privacy mail and invitations are sent from (OP-103). Creating it registers the domain with the mail provider and returns the DNS records to publish; publish them, and the domain is verified (the resource reads `status` back). Any change recreates it.
---

# bivrotha_sender_domain (Resource)

A domain the org's privacy mail and invitations are sent from (OP-103). Creating it registers the domain with the mail provider and returns the DNS records to publish; publish them, and the domain is verified (the resource reads `status` back). Any change recreates it.

API: GET/POST/DELETE `/api/v1/sender-domains`.

## Example Usage

```terraform
resource "bivrotha_sender_domain" "privacy" {
  domain     = "mail.example.com"
  from_local = "privacy"
}
```

## Schema

### Arguments

- `domain` (String, Required, forces replacement) The domain, e.g. `mail.example.com`.
- `from_local` (String, Optional, forces replacement) The part before the @ of the sender address; default `privacy`.

### Read-Only

- `id` (String) Resource id.
- `status` (String, Read-only) `pending`, `verified` or `failed`.

## Import

```shell
terraform import bivrotha_sender_domain.this '<domain>'
```
