---
page_title: "bivrotha_analytics_monitor Resource - bivrotha"
subcategory: ""
description: |-
  A volume monitor (OP-85): alerts when an event, a source or an API key drops to zero, spikes, or goes silent (no event for silent_minutes).
---

# bivrotha_analytics_monitor (Resource)

Deprecated: renamed `bivrotha_monitor`; the two behave alike, so move the resource with a `moved` block. A volume monitor (OP-85): alerts when an event, a source or an API key drops to zero, spikes, or goes silent (no event for `silent_minutes`). Watch exactly one of `event`, `source_id` and `key_id`. Windows start at 5 minutes; monitors on a source or key and silent monitors are checked every minute. Destroy deletes the monitor and its alert history.

API: GET/POST/PATCH/DELETE `/api/v1/analytics/monitors`.

## Example Usage

```terraform
# Alert when the backend source has sent nothing for 10 minutes.
resource "bivrotha_analytics_monitor" "backend_silent" {
  name           = "backend stopped"
  source_id      = bivrotha_source.backend.id
  rule           = "silent"
  silent_minutes = 10
  channels = jsonencode([
    { kind = "email", to = "oncall@example.com" },
    { kind = "webhook", url = "https://chat.example.com/incoming/T000" },
  ])
}
```

## Schema

### Arguments

- `name` (String, Required) Monitor name (up to 120 characters).
- `channels` (String, Required) JSON list (use `jsonencode`) of `{kind = "email", to}` or `{kind = "webhook", url}` (public https).
- `event` (String, Optional) The event name to watch. Set exactly one of `event`, `source_id` and `key_id`.
- `source_id` (String, Optional) The source to watch (a property id names its built-in `default` source).
- `key_id` (String, Optional) The API key to watch.
- `property_id` (String, Optional) Only events of this property (event and source targets).
- `rule` (String, Optional) `drop_to_zero`, `spike`, `both` (default) or `silent`. `silent` needs `source_id` or `key_id` and `silent_minutes`.
- `factor` (Number, Optional) Spike multiple of the usual volume (1.1 to 100). Default 2.
- `window_minutes` (Number, Optional) Window of `drop_to_zero`, `spike` and `both`, in minutes (5 to 1440, steps of 5); compared with the same window over the previous 7 days. Default 60.
- `min_baseline` (Number, Optional) A usual volume under this is too quiet to judge. Default 5.
- `silent_minutes` (Number, Optional) Rule `silent`: alert when the target has had no event for this many minutes (5 to 1440).
- `active_hours` (String, Optional) Rule `silent`: JSON `{"fromHour": 8, "toHour": 18}` (UTC hours; from above to wraps midnight). The monitor is only checked inside them.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_analytics_monitor.this '<monitorId>'
```
