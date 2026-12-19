resource "bivrotha_vault_key" "this" {
  wrap_url   = "https://keys.example.com/v1/wrap"
  unwrap_url = "https://keys.example.com/v1/unwrap"
  key_ref    = "prod-2026"
  # a bearer token, or a PEM bundle (certificate and private key) for mutual TLS
  credential = var.key_service_token
}
