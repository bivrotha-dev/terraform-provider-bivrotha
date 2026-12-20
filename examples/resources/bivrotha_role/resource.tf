resource "bivrotha_role" "auditor" {
  name        = "auditor"
  description = "Reads data and the audit log"
  permissions = ["data.read", "audit.read"]
}
