# The growth team may change development properties and only read production ones.
resource "bivrotha_team_grant" "growth_dev" {
  team_id     = bivrotha_team.growth.id
  role        = "developer"
  environment = "dev"
}

resource "bivrotha_team_grant" "growth_prod" {
  team_id     = bivrotha_team.growth.id
  role        = "viewer"
  environment = "prod"
}
