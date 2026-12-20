---
page_title: "bivrotha_audience_destination Resource - bivrotha"
subcategory: ""
description: |-
  An audience bound to an existing destination, with the binding's own settings.
---

# bivrotha_audience_destination (Resource)

An audience bound to an existing destination, with the binding's own settings (a list id, an audience id). A destination with at least one binding receives audience events only through its bindings. Destroy removes the binding, not the destination. Needs a destination whose catalog entry has an audience-sync action (`audienceSync`). A binding has no update route: every change replaces it.

API: GET/POST/DELETE `/api/v1/destinations/{id}/bindings`.

## Example Usage

```terraform
resource "bivrotha_audience_destination" "newsletter" {
  destination_id = bivrotha_destination.mailer.id
  audience_id    = bivrotha_audience.subscribers.id
  config         = jsonencode({ list_id = "123" })
  events         = ["audience_entered", "audience_exited"]
}
```

## Schema

### Arguments

- `destination_id` (String, Required) Id of the destination.
- `audience_id` (String, Required) Id of the audience.
- `config` (String, Optional, Sensitive) JSON object (use `jsonencode`) with the driver's binding fields, e.g. `{"list_id":"123"}`. Kept from the configuration: the API returns digests only.
- `events` (Set of String, Optional) `audience_entered` and/or `audience_exited`; unset = both.
- `sync` (Boolean, Optional) Send the audience's current members when the binding is created. Default true.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_audience_destination.example '<destinationId>/<bindingId>'
```
