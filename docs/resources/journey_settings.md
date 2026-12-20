---
page_title: "bivrotha_journey_settings Resource - bivrotha"
subcategory: ""
description: |-
  The org-wide journey settings (JRN-3, MK-70): the most messages one person gets across every journey in a window, and the switch for event-entry journeys. One per org. Destroy removes the cap and turns event journeys on.
---

# bivrotha_journey_settings (Resource)

The org-wide journey settings (JRN-3, MK-70): the most messages one person gets across every journey in a window, and the switch for event-entry journeys. One per org. Destroy removes the cap and turns event journeys on.

API: GET/PUT `/api/v1/journeys/settings`.

## Example Usage

```terraform
resource "bivrotha_journey_settings" "this" {
  frequency_cap_max      = 3
  frequency_cap_per_secs = 86400
}
```

## Schema

### Arguments

- `frequency_cap_max` (Number, Optional) Most messages one person gets in the window; unset (with the window) = no cap.
- `frequency_cap_per_secs` (Number, Optional) The window, in seconds.
- `journey_events` (Boolean, Optional) `false` stops event-entry journeys, wait_event releases and exit_on for the org. Default true.

### Read-Only

- `id` (String) Resource id.


## Import

```shell
terraform import bivrotha_journey_settings.this 'default'
```
