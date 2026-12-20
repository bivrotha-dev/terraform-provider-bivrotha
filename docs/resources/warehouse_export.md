---
page_title: "bivrotha_warehouse_export Resource - bivrotha"
subcategory: ""
description: |-
  A scheduled warehouse export (PRO-13, WH-2). Only `active`, `on_erasure` and `contract_version` change in place; any design change replaces it.
---

# bivrotha_warehouse_export (Resource)

A scheduled warehouse export (PRO-13, WH-2). Only `active`, `on_erasure` and `contract_version` change in place; any design change replaces it.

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
- `include` (List of String, Optional, forces replacement) profiles only: the sections each row holds (traits, aspects, preferences, interests, segments, predictions, computed, state, identities, consent, activity, affinities). Left out: traits, preferences, identities, consent, activity. Values from the network are never written.
- `kinds` (List of String, Optional, forces replacement) profile_changes only (PF-108): the change kinds the export carries, at most 40; left out, every kind. Any other dataset answers 400.
- `include_derived` (Bool, Optional, forces replacement) profiles only: also write values the platform worked out (class C). Default false.
- `contract_version` (Number, Optional) The column contract the files follow (`GET /api/v1/warehouse/exports/contracts`). Left out, a new export takes the dataset's current version. Changing it moves the export to that version from its next run.
- `csv_formula_guard` (Bool, Optional, forces replacement) CSV, contract version 2 and later: prefix a text cell that starts with `=` `+` `-` `@` tab or CR with an apostrophe. Default true; turn off for a load into a warehouse.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_warehouse_export.this '<exportId>'
```
