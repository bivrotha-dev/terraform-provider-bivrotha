resource "bivrotha_service_account_token" "deploy" {
  service_account_id = bivrotha_service_account.ci.id
  name               = "deploy"
  expires_in_days    = 90
  scopes             = ["keys:read", "properties:read"]
  allowed_ips        = ["203.0.113.0/24"]

  # Replace the token on the first plan within 14 days of its expiry.
  rotate_before_days = 14
}

output "deploy_token" {
  value     = bivrotha_service_account_token.deploy.token
  sensitive = true
}
