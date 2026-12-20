---
page_title: "bivrotha_warehouse_export Resource - bivrotha"
subcategory: ""
description: |-
  A scheduled warehouse export (PRO-13, WH-2). Only `active` and `on_erasure` change in place; any design change replaces it.
---

# bivrotha_warehouse_export (Resource)

A scheduled warehouse export (PRO-13, WH-2). Only `active` and `on_erasure` change in place; any design change replaces it.

API: GET/POST `/api/v1/warehouse/exports`, PATCH/DELETE `/api/v1/warehouse/exports/{id}`.

## Example Usage

```terraform
resource "bivrotha_warehouse_export" "events" {
  name          = "events-daily"
  connection_id = bivrotha_warehouse_connection.lake.id
  dataset       = "events"
}
```

## Schema

### Arguments

- `name` (String, Required, forces replacement)
- `connection_id` (String, Required, forces replacement)
- `dataset` (String, Required, forces replacement)
- `format` (String, Optional, forces replacement) ndjson.gz, csv or parquet (typed columns, see the export schemas).
- `partition` (String, Optional, forces replacement) dt (one folder per UTC day, the API default for a new export) or none.
- `prefix` (String, Optional, forces replacement)
- `purpose` (String, Optional, forces replacement)
- `interval_seconds` (Number, Optional, forces replacement)
- `active` (Bool, Optional) Default true.
- `on_erasure` (String, Optional) `forward` (default): each run also writes `_erasures/<run>.ndjson.gz` with the people erased or restricted since the last run. `none`: the export is listed in the request's evidence as not called. Changes in place.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_warehouse_export.this '<exportId>'
```
