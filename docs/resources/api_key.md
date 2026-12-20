---
page_title: "bivrotha_api_key Resource - bivrotha"
subcategory: ""
description: |-
  The metadata of an API key (API-5, API-11): scopes, IP allow list, description, labels and test mode. The resource never creates a key and never holds a secret (it is shown once: `bivrotha keys issue`): create adopts the live key of the same name, destroy revokes it. Sensitive (DX-68): an approval is needed when the org gates keys.
---

# bivrotha_api_key (Resource)

The metadata of an API key (API-5, API-11): scopes, IP allow list, description, labels and test mode. The resource never creates a key and never holds a secret (it is shown once: `bivrotha keys issue`): create adopts the live key of the same name, destroy revokes it. Sensitive (DX-68): an approval is needed when the org gates keys.

API: GET/PATCH/DELETE `/api/v1/keys`.

## Example Usage

```terraform
resource "bivrotha_api_key" "ci" {
  name        = "ci"
  description = "CI deploys"
  scopes      = ["ingest"]
  allowed_ips = ["203.0.113.0/24"]
}
```

## Schema

### Arguments

- `name` (String, Required) The key's name; create adopts the live key of this name.
- `description` (String, Optional) Free text.
- `scopes` (List of strings, Optional) Key scopes (ingest, read, ..., or a `source:`/`tag:` label).
- `allowed_ips` (List of strings, Optional) IP addresses or CIDR ranges the key may be used from; empty = any.
- `labels` (String, JSON, Optional) Labels as JSON (use `jsonencode`).
- `test_mode` (Boolean, Optional) Every call made with the key is a test call. Default false.

### Read-Only

- `id` (String) Resource id.


## Import

```shell
terraform import bivrotha_api_key.this '<key id>'
```
