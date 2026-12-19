---
page_title: "bivrotha_http_destination Resource - bivrotha"
subcategory: ""
description: |-
  A custom HTTP destination (catalog entry http.template): each event is sent as a request you define.
---

# bivrotha_http_destination (Resource)

A custom HTTP destination (catalog entry `http.template`): each event is sent as a request you define.

API: POST/GET `/api/v1/destinations`, PUT/PATCH/DELETE `/api/v1/destinations/{id}`.

## Example Usage

```terraform
resource "bivrotha_http_destination" "consent_sync" {
  name   = "Consent sync"
  config = { api_key = var.partner_api_key }
  events = ["consent_*"]
  template = jsonencode({
    method  = "PUT"
    url     = "https://api.example.com/people/{{ event.subject }}"
    headers = { "X-Api-Key" = "{{ secret.api_key }}" }
    purpose = "analytics"
    bodies = {
      "*" = {
        email_sha = "{{ event.attributes.email | trim | lower | sha256 }}"
        at        = "{{ event.occurred_at | unix }}"
      }
    }
  })
  field_map = {
    plan = jsonencode({ from = "traits.plan", default = "free" })
    who  = "subject"
  }
}
```

## Schema

### Arguments

- `name` (String, Required)
- `template` (String, Required) The request as a JSON object: `method` (`GET`, `POST`, `PUT`, `PATCH`, `DELETE`), `url` (https; `{{ }}` only in the path and query), `headers`, `auth`, `body` or `bodies` (one body per event name; a trailing `*` is a prefix, `*` every other name), `batch`, `ratePerSec` and `purpose` (the consent purpose, lower case). Strings are templates over `{{ event.* }}`, `{{ consent.* }}` and `{{ secret.<name> }}`; a credential written as a literal is refused.
- `config` (Map of String, Optional, Sensitive) Secrets by name (letters, digits, `_`), read in the template as `{{ secret.<name> }}`. The API returns no values.
- `enabled` (Boolean, Optional) Defaults to `true`.
- `events` (Set of String, Optional) Event names to send (a trailing `*` is a prefix). Unset sends every event.
- `field_map` (Map of String, Optional) Attribute to a source path (`traits.email`), or to a rule as JSON object text such as `jsonencode({ from = "attributes.price", cast = "number" })`. Applied before the body is rendered.
- `property_ids` (Set of String, Optional) Only events of these properties are delivered.
- `environments` (Set of String, Optional) Only events of properties in these environments (`dev`, `staging`, `prod`) are delivered.
- `filter` (String, Optional) A condition over the event as JSON, as on `bivrotha_destination`.

### Read-Only

- `id` (String) Destination id.

## Import

```shell
terraform import bivrotha_http_destination.example <id>
```

Re-apply `config` after an import: secrets are never read back.
