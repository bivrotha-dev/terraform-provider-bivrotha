resource "bivrotha_schema" "order_placed" {
  event_name = "order.placed"
  json_schema = jsonencode({
    type       = "object"
    required   = ["order_id"]
    properties = { order_id = { type = "string" }, total = { type = "number" } }
  })
}
