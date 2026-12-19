resource "bivrotha_property_app_clients" "apps" {
  property_id    = bivrotha_property.app.id
  app_write_mode = "attested"
  app_clients = jsonencode([
    {
      platform    = "ios"
      appId       = "com.example.app"
      attestation = { provider = "ios_attest", teamId = "ABCDE12345" }
    },
    { platform = "android", appId = "com.example.app" },
  ])
}
