resource "bivrotha_journey" "welcome" {
  name       = "welcome"
  status     = "live"
  definition = jsonencode({ trigger = "signup", steps = [] })
}
