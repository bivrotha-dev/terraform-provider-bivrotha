---
page_title: "bivrotha_dashboard Resource - bivrotha"
subcategory: ""
description: |-
  An analytics dashboard (AN-6): saved reports shown together, in the order listed. Destroy deletes the dashboard, not its reports.
---

# bivrotha_dashboard (Resource)

An analytics dashboard (AN-6): saved reports shown together, in the order listed. Destroy deletes the dashboard, not its reports.

API: GET/POST/PATCH/DELETE `/api/v1/analytics/dashboards`.

## Example Usage

```terraform
resource "bivrotha_dashboard" "growth" {
  name       = "Growth"
  report_ids = [bivrotha_report.weekly_sales.id]
}
```

## Schema

### Arguments

- `name` (String, Required) Dashboard name (up to 120 characters).
- `description` (String, Optional) Free text.
- `report_ids` (List of strings, Required) Ids of the reports, in order.

### Read-Only

- `id` (String) Resource id.


## Import

```shell
terraform import bivrotha_dashboard.this '<dashboard id>'
```
