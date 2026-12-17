resource "bivrotha_connector_source" "stripe" {
  connector   = "stripe"
  source_key  = "acct_123"
  property_id = bivrotha_property.shop.id
  secret      = var.stripe_webhook_secret
  purposes    = ["PURPOSE_ANALYTICS"]
}
