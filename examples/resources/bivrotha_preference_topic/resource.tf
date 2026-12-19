resource "bivrotha_preference_topic" "promotions" {
  key      = "promotions"
  label    = "Promotions and offers"
  defaults = jsonencode({ email = true, sms = false })
}

resource "bivrotha_preference_topic" "orders" {
  key      = "order_updates"
  label    = "Order updates"
  required = true
}
