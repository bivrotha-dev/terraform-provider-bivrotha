resource "bivrotha_destination" "hook" {
  catalog_id = "webhook"
  name       = "Orders webhook"
  config     = { url = "https://example.com/hook" }
  enabled    = true
}
