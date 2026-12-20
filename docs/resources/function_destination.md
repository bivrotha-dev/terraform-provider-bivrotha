---
page_title: "bivrotha_function_destination Resource - bivrotha"
subcategory: ""
description: |-
  A destination whose request is built by your JavaScript (catalog entry custom.function).
---

# bivrotha_function_destination (Resource)

A destination whose request is built by your JavaScript (catalog entry `custom.function`). The code runs in the engine sandbox (no network, 20 ms and 4 MiB per call); Bivrotha sends the request it returns, with retries, the consent gate and the delivery log.

API: POST/GET `/api/v1/destinations`, PUT/PATCH/DELETE `/api/v1/destinations/{id}`.

## Example Usage

```terraform
resource "bivrotha_function_destination" "orders" {
  name            = "Orders to the vendor"
  consent_purpose = "analytics"
  allowed_hosts   = ["api.vendor.example"]
  config          = { API_KEY = var.vendor_api_key }
  events          = ["order_completed"]
  source          = <<-JS
    function request(event, config) {
      return {
        method: "POST",
        url: "https://api.vendor.example/v1/events",
        headers: { authorization: "Bearer {{ secret.API_KEY }}" },
        body: { name: event.name }
      };
    }
  JS
}
```

## Schema

### Arguments

- `name` (String, Required) Display name.
- `source` (String, Required) JavaScript defining `function request(event, config)` that returns `{method, url, headers?, body?}` or `null` to send nothing. At most 64 KiB.
- `allowed_hosts` (Set of String, Required) Exact lower-case hosts (1 to 5) the request may go to, over https on the default port; redirects are not followed.
- `consent_purpose` (String, Required) The purpose a person must have granted.
- `config` (Map of String, Optional, Sensitive) Secrets by name (letters, digits, `_`), written `{{ secret.<name> }}` in what the function returns; keys starting `public_` are also passed to the function as `config`. The API returns no values.
- `enabled` (Boolean, Optional) Whether delivery is on. Defaults to `true`.
- `events` (Set of String, Optional) Event names to send (a trailing `*` is a prefix); unset sends every event.
- `transformation` (String, Optional) Name of a `bivrotha_transformation` with scope `destination`, run on each event before the function.
- `event_names` (Map of String, Optional) Event name to the name the function receives.

### Read-Only

- `id` (String) Destination id.

## Import

```shell
terraform import bivrotha_function_destination.example <id>
```

Re-apply `config` after an import: secrets are never read back.
