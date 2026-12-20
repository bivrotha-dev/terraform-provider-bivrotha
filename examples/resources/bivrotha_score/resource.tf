resource "bivrotha_score" "account_health" {
  name = "account_health"
  terms = jsonencode([
    {
      id        = "listing_recency"
      weight    = 2
      input     = { type = "computed", name = "days_since_last_listing" }
      transform = { type = "linear", min = 0, max = 30 }
      invert    = true
    },
    {
      id        = "dead_connection"
      weight    = 3
      input     = { type = "audience", audienceId = "0190a1b2-c3d4-4e5f-8a9b-0c1d2e3f4a5b" }
      transform = { type = "present" }
      invert    = true
    },
  ])
  bands = jsonencode([
    { name = "critical", below = 0.4 },
    { name = "at_risk", below = 0.7 },
    { name = "healthy" },
  ])
  aspect      = "account.account_health"
  band_values = jsonencode({ critical = "critical", at_risk = "at_risk", healthy = "healthy" })
}
