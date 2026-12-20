resource "bivrotha_org" "this" {
  support_access     = "on_approval"
  technical_contacts = ["oncall@example.com"]
  billing_contacts   = ["finance@example.com"]
  security_contacts  = ["security@example.com"]
}
