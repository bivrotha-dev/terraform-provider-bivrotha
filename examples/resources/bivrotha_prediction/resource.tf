resource "bivrotha_prediction" "churn" {
  name     = "churn"
  features = ["visits_30d", "orders_90d"]
  purpose  = "PURPOSE_ANALYTICS"
}
