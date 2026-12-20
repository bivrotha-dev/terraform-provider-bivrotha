---
page_title: "bivrotha_report Resource - bivrotha"
subcategory: ""
description: |-
  A saved analytics report (AN-6): the definition POST /analytics/reports takes, and an optional email schedule. Destroy deletes the report.
---

# bivrotha_report (Resource)

A saved analytics report (AN-6): the definition POST /analytics/reports takes, and an optional email schedule. Destroy deletes the report.

API: GET/POST/PATCH/DELETE `/api/v1/analytics/reports`.

## Example Usage

```terraform
resource "bivrotha_report" "weekly_sales" {
  name       = "Weekly sales"
  definition = jsonencode({ metric = "events", event = "order_completed", window_days = 7 })
}
```

## Schema

### Arguments

- `name` (String, Required) Report name (up to 120 characters).
- `description` (String, Optional) Free text.
- `definition` (String, JSON, Required) The report as JSON (use `jsonencode`).
- `schedule` (String, JSON, Optional) JSON `{...}` of when and to whom the report is emailed; unset = never.

### Read-Only

- `id` (String) Resource id.


## Import

```shell
terraform import bivrotha_report.this '<report id>'
```
