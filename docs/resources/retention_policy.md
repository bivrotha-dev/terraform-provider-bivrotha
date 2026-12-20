---
page_title: "bivrotha_retention_policy Resource - bivrotha"
subcategory: ""
description: |-
  An event retention policy (CON-8, CS-54): events matching the scope are deleted once older than `days`. The shortest matching policy wins, and a policy can only shorten the event window (GET /retention `maxDays`). Set at least one of event_name, purpose, property_id and region; an unset one means any.
---

# bivrotha_retention_policy (Resource)

An event retention policy (CON-8, CS-54): events matching the scope are deleted once older than `days`. The shortest matching policy wins, and a policy can only shorten the event window (GET /retention `maxDays`). Set at least one of event_name, purpose, property_id and region; an unset one means any.

API: GET/PUT/DELETE `/api/v1/retention`.

## Example Usage

```terraform
resource "bivrotha_retention_policy" "eu_analytics" {
  purpose = "analytics"
  region  = "EU"
  days    = 90
}
```

## Schema

### Arguments

- `event_name` (String, Optional, forces replacement) Event the policy covers; unset = any.
- `purpose` (String, Optional, forces replacement) Purpose (analytics, advertising, personalization, recommendations, measurement, research, security, clean_room); unset = any.
- `property_id` (String, Optional, forces replacement) Property id; unset = any.
- `region` (String, Optional, forces replacement) Visitor region: a group (EU, EEA, UK), a country (DE) or a subdivision (CA-QC); unset = any.
- `days` (Number, Required) Days to keep matching events (1 or more).

### Read-Only

- `id` (String) Resource id.


## Import

```shell
terraform import bivrotha_retention_policy.this '<event>/<purpose>/<property id>/<region>  (* for any, e.g. */analytics/*/EU)'
```
