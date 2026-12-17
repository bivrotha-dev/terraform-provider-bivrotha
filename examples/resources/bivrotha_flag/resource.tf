resource "bivrotha_flag" "checkout" {
  property_id     = bivrotha_property.shop.id
  key             = "checkout_v2"
  enabled         = true
  default_variant = "control"
  variants        = jsonencode([{ key = "control", weight = 50 }, { key = "new", weight = 50 }])
  rollout_pct     = 100
}
