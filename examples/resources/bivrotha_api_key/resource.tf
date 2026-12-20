resource "bivrotha_api_key" "ci" {
  name        = "ci"
  description = "CI deploys"
  scopes      = ["ingest"]
  allowed_ips = ["203.0.113.0/24"]
}
