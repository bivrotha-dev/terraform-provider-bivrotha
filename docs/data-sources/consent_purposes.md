---
page_title: "bivrotha_consent_purposes Data Source - bivrotha"
subcategory: ""
description: |-
  The consent purpose vocabulary.
---

# bivrotha_consent_purposes (Data Source)

The consent purpose vocabulary. API: GET `/api/v1/consent/purposes`.

## Example Usage

```terraform
data "bivrotha_consent_purposes" "all" {}

output "consent_purposes_count" {
  value = data.bivrotha_consent_purposes.all.total
}
```

## Schema

### Read-Only

- `items` (String) The rows as a JSON list (use `jsondecode`).
- `total` (Number) Number of rows.
