resource "bivrotha_group_token_policy" "sellers" {
  enabled             = true
  relationship_traits = ["tier", "note"]
  analytics_attrs     = ["brand"]
  min_count           = 10
  max_ttl_seconds     = 3600
}
