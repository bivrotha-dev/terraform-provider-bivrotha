resource "bivrotha_lookalike_config" "this" {
  k              = 200
  horizon_days   = 30
  outcomes       = ["conversion", "aov", "categories", "next_items", "channel"]
  network_opt_in = false
  dp_epsilon     = 1.0
}
