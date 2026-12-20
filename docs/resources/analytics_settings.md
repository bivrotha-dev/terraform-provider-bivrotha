---
page_title: "bivrotha_analytics_settings Resource - bivrotha"
subcategory: ""
description: |-
  The org's analytics time zone and week start (AJ-89).
---

# bivrotha_analytics_settings (Resource)

The org's analytics time zone and week start (AJ-89). `tz` is the IANA zone days, weeks and months are cut in when a request names none and is not about one property that has its own zone (a date-only `from` and `to` are that zone's midnight); `week_start` is the first day of weekly buckets. There is one per org; destroy sets `UTC` and `monday` again. The smallest group cohort of the same API row is not managed here. Needs `org.manage`.

API: GET/PUT `/api/v1/analytics/settings`.

## Example Usage

```terraform
# Days, weeks and months in analytics start at New York midnight; weeks start on Sunday.
resource "bivrotha_analytics_settings" "this" {
  tz         = "America/New_York"
  week_start = "sunday"
}
```

## Schema

### Arguments

- `tz` (String, Optional) IANA time zone, for example America/New_York. Default `UTC`.
- `week_start` (String, Optional) First day of the week: `monday` or `sunday`. Default `monday`.

### Read-Only

- `id` (String) Resource id: `analytics_settings`.

## Import

```shell
terraform import bivrotha_analytics_settings.this analytics_settings
```
