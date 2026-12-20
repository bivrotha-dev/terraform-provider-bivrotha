resource "bivrotha_journey" "welcome" {
  name       = "welcome"
  status     = "live"
  definition = jsonencode({
    entry = { type = "event", name = "signup" }
    start = "done"
    steps = { done = { type = "exit" } }
  })
}
