resource "bivrotha_warehouse_connection" "dw" {
  name    = "dw"
  driver  = "postgres"
  secrets = jsonencode({ dsn = var.warehouse_dsn })
}
