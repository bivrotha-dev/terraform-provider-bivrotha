resource "bivrotha_profile_panel" "this" {
  include = ["computed", "groups"]
  traits  = ["plan", "store_count"]
  top     = 5
}
