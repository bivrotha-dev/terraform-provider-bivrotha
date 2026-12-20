resource "bivrotha_rights_policy" "this" {
  mode            = "notify_then_auto"
  auto_after_days = 7
  contact_url     = "https://example.com/privacy"
}
