---
page_title: "bivrotha_property_conversions Resource - bivrotha"
subcategory: ""
description: |-
  The events that count as a conversion for one property, in order; one is primary.
---

# bivrotha_property_conversions (Resource)

The events that count as a conversion for one property (MK-54), in order; one is primary (the first when none is marked). Attribution, time-to-convert, content, experiments, journeys, lookalike outcomes and the benchmark read it. A change rewrites the stored conversions of the last 90 days. Destroy returns the property to the built-in events (purchase, order_completed, checkout_completed, conversion).

API: GET/PUT/DELETE `/api/v1/analytics/conversions`.

## Example Usage

```terraform
resource "bivrotha_property_conversions" "shop" {
  property_id = "0b9f3c1e-5d2a-4a57-9a43-1c6f0e8d7b21"
  conversions = jsonencode([
    { event = "purchase", valueAttr = "total" },
    { event = "trial_started", primary = true },
  ])
}
```

## Schema

### Arguments

- `property_id` (String, Required, forces replacement) Property id.
- `conversions` (String, Required) The list as JSON (use `jsonencode`): `[{event, valueAttr?, primary?}]`, 1-20 events.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_property_conversions.this '<property_id>'
```
