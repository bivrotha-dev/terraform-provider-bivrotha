resource "bivrotha_identity_kind" "member" {
  name          = "member_id"
  label         = "Membership number"
  may_merge     = true
  verified_only = true
}

resource "bivrotha_identity_kind" "chat" {
  name              = "chat_id"
  limit_per_profile = 3
}
