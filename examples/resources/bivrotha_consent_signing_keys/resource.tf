resource "bivrotha_consent_signing_keys" "shop" {
  property_id = bivrotha_property.shop.id
  keys = jsonencode([
    { kid = "cmp-2026-01", kty = "OKP", crv = "Ed25519", x = "11qYAYKxCrfVS_7TyWQHOg7hcvPapiMlrwIaaPcHURo", use = "cmp", notBefore = null, notAfter = null, label = "consent platform" },
  ])
}
