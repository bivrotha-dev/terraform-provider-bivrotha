resource "bivrotha_transformation" "drop_debug" {
  name       = "drop-debug"
  event_name = "*"
  kind       = "dsl"
  spec       = jsonencode({ ops = [{ op = "remove", path = "/debug" }] })
}

# Only for events from one source, and after the transformations with a lower order.
resource "bivrotha_transformation" "drop_internal" {
  name    = "drop-internal"
  kind    = "dsl"
  sources = ["shop-web"]
  order   = 20
  spec    = jsonencode({ ops = [{ op = "drop_event", if = { path = "internal", eq = true } }] })
}
