---
page_title: "bivrotha_warehouse_model Resource - bivrotha"
subcategory: ""
description: |-
  A warehouse sync model: each row of the query becomes an event. Changing any field except `interval_seconds` replaces the model.
---

# bivrotha_warehouse_model (Resource)

A warehouse sync model: each row of the query becomes an event. Changing any field except `interval_seconds` replaces the model.

API: GET/POST/DELETE `/api/v1/warehouse/models`.

## Example Usage

```terraform
resource "bivrotha_warehouse_model" "orders" {
  name          = "orders"
  property_id   = bivrotha_property.shop.id
  driver        = "postgres"
  connection_id = bivrotha_warehouse_connection.dw.id
  query         = "select id, customer_id, created_at from orders"
  primary_key   = ["id"]
  mapping       = jsonencode({ subjectColumn = "customer_id", timeColumn = "created_at", purposes = ["PURPOSE_ANALYTICS"] })
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement)
- `property_id` (String, Required, forces replacement)
- `driver` (String, Required) `postgres`, `mysql`, `bigquery`, `snowflake` or `databricks`.
- `connection_id` (String, Optional, forces replacement) Self-serve warehouse connection.
- `dsn_env` (String, Optional, deprecated) Operator-only `BV_WH_*` env var; refused unless the
  operator sets `BV_WH_ALLOW_DSN_ENV=1`. Use `connection_id`.
- `query` (String, Required)
- `primary_key` (List of String, Required)
- `watermark_column` (String, Optional)
- `interval_seconds` (Number, Optional) Defaults to 3600.
- `mapping` (String, Required) Column mapping as JSON (use `jsonencode`): subjectColumn, timeColumn, purposes and `target` (events by default; traits, preferences, consent, audience_members, groups, external_ids, refunds or catalog), each target with its own columns. Example for a table of consent changes: `jsonencode({ target = "consent", subjectColumn = "customer_id", purposesColumn = "purposes" })`.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_warehouse_model.this '<model id>'
```
