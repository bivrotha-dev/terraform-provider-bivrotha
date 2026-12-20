---
page_title: "bivrotha_connector_source Resource - bivrotha"
subcategory: ""
description: |-
  An inbound connector source such as Stripe or Shopify. Secrets are sealed on the server and never read back. Any change registers the source again.
---

# bivrotha_connector_source (Resource)

An inbound connector source such as Stripe or Shopify. Secrets are sealed on the server and never read back. Any change registers the source again.

API: GET/POST `/api/v1/connectors`, DELETE `/api/v1/connectors/{connector}/{sourceKey}`.

## Example Usage

```terraform
resource "bivrotha_connector_source" "stripe" {
  connector   = "stripe"
  source_key  = "acct_123"
  property_id = bivrotha_property.shop.id
  secret      = var.stripe_webhook_secret
  purposes    = ["PURPOSE_ANALYTICS"]
}
```

## Schema

### Arguments

- `connector` (String, Required, forces replacement)
- `source_key` (String, Required, forces replacement)
- `property_id` (String, Required, forces replacement)
- `secret` (String, Required, Sensitive) Webhook signing secret (write-only).
- `api_token` (String, Optional, Sensitive) Write-only.
- `purposes` (List of String, Optional)
- `mapping` (String, Optional) JSON, write-only. With `preset`, its keys override the preset's.
- `preset` (String, Optional, forces replacement) Generic connector: the id of a catalog webhook preset; its mapping is read from `GET /api/v1/integrations`. Write-only.
- `subject_metadata_key` (String, Optional, forces replacement) Billing connectors: the metadata key of the provider's object that holds your own account id (default `bivrotha_account_id`). Write-only.

### Read-Only

- `id` (String) Resource id.

## Import

```shell
terraform import bivrotha_connector_source.this '<connector>/<source_key>'
```
