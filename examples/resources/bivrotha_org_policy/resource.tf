resource "bivrotha_org_policy" "this" {
  require_mfa          = true
  session_max_hours    = 8
  session_idle_minutes = 30
  allowed_ips          = ["198.51.100.0/24"]
}
