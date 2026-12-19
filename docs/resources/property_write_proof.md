---
page_title: "bivrotha_property_write_proof Resource - bivrotha"
subcategory: ""
description: |-
  What a property's public-key writes must prove, and whether the image pixel accepts a request with no origin.
---

# bivrotha_property_write_proof (Resource)

What a property's public-key writes must prove (`write_proof`) and whether the image pixel accepts a request with no origin (`pixel_without_origin`).

- `origin`: the request's `Origin` must be an allowed domain or app origin (the default).
- `monitor`: as `origin`; writes that would fail under `visitor_token` are accepted with a receipt warning and counted, so you can see what would break.
- `visitor_token`: every public-key write needs an `X-Bivrotha-Visitor` token your server minted for the event's anonymous id. Native apps that send no `Origin` can write, and a forged `Origin` is not enough.

Destroy goes back to `origin` and `false`. Visitor tokens must be enabled on the edge: a write that answers `501 not_configured` means they are not. See the guide [Prove where an app's writes come from](https://bivrotha.com/docs/guides/app-write-proof).

API: PATCH `/api/v1/properties/{id}` (`writeProof`, `pixelWithoutOrigin`).

## Example Usage

```terraform
# Native apps send no Origin header: they prove where their writes come from with a visitor token.
resource "bivrotha_property_write_proof" "app" {
  property_id          = bivrotha_property.app.id
  write_proof          = "visitor_token"
  pixel_without_origin = false
}
```

## Schema

### Arguments

- `property_id` (String, Required, forces replacement) Property id.
- `write_proof` (String, Optional, default `origin`) origin, monitor or visitor_token. visitor_token needs visitor tokens enabled on the edge (a write that answers 501 not_configured means they are not).
- `pixel_without_origin` (Boolean, Optional, default `false`) Accept GET /v1/pixel with neither Origin nor Referer (an <img> in an email).

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_property_write_proof.this '<property_id>'
```
