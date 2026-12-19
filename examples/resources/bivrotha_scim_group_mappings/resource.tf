resource "bivrotha_scim_group_mappings" "this" {
  group_mappings = jsonencode([
    { group = "Engineering", role = "developer" },
    { group = "Data", role = "analyst", environment = "prod" },
  ])
}
