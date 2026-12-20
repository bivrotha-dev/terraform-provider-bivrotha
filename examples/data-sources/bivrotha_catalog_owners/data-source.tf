data "bivrotha_catalog_owners" "held" {
  catalog = "default"
  status  = "suspended"
}

output "held_owners" {
  value = data.bivrotha_catalog_owners.held.total
}
