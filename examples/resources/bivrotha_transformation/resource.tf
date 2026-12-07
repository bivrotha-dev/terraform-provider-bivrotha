resource "bivrotha_transformation" "drop_debug" {
  name       = "drop-debug"
  event_name = "*"
  kind       = "dsl"
  spec       = jsonencode({ ops = [{ op = "remove", path = "/debug" }] })
}
