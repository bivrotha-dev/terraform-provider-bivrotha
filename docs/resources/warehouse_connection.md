---
page_title: "bivrotha_warehouse_connection Resource - bivrotha"
subcategory: ""
description: |-
  A self-serve warehouse connection (WH-1). Secrets are sealed server-side and never read back; changing them rotates them in place. Other changes replace the connection, which the API refuses while a model or export uses it.
---

# bivrotha_warehouse_connection (Resource)

A self-serve warehouse connection (WH-1). Secrets are sealed server-side and never read back; changing them rotates them in place. Other changes replace the connection, which the API refuses while a model or export uses it.

API: GET/POST `/api/v1/warehouse/connections`, PUT/DELETE `/api/v1/warehouse/connections/{id}`.

## Example Usage

```terraform
resource "bivrotha_warehouse_connection" "dw" {
  name    = "dw"
  driver  = "postgres"
  secrets = jsonencode({ dsn = var.warehouse_dsn })
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement)
- `driver` (String, Required, forces replacement)
- `config` (String (JSON), Optional, forces replacement)
- `secrets` (String (JSON), Required, Sensitive, write-only)

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_warehouse_connection.this '<connection_id>'
```
