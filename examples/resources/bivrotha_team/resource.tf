# People who hold roles together; give the team roles with bivrotha_team_grant.
resource "bivrotha_team" "growth" {
  name        = "growth"
  description = "Growth marketing and analytics"
  member_user_ids = [
    "5b0f3d8e-2a4c-4f7e-9d1b-6c3a8e1f2b40",
  ]
}
