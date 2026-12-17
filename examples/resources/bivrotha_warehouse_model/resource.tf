resource "bivrotha_warehouse_model" "orders" {
  name         = "orders"
  property_id  = bivrotha_property.shop.id
  driver       = "postgres"
  dsn_env      = "BV_WH_SHOP"
  query        = "select id, customer_id, created_at from orders"
  primary_key  = ["id"]
  mapping      = jsonencode({ subjectColumn = "customer_id", timeColumn = "created_at", purposes = ["PURPOSE_ANALYTICS"] })
}
