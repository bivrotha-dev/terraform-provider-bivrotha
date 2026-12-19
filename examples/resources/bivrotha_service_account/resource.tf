resource "bivrotha_service_account" "ci" {
  name        = "ci-pipeline"
  role        = "developer"
  purposes    = ["analytics"]
  environment = "staging"
}
