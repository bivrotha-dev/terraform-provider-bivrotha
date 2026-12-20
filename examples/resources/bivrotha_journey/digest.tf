# A weekly digest of recommendations, sent at the hour the neighbours engage in most (RC-92, RC-110).
resource "bivrotha_journey" "weekly_digest" {
  name   = "weekly-digest"
  status = "live"
  definition = jsonencode({
    entry = { type = "schedule", segment_id = "active-readers", cron = "0 6 * * 1" }
    start = "digest"
    steps = {
      digest = {
        type          = "send"
        destination   = "email"
        template      = "weekly_digest"
        purpose       = "advertising"
        send_at       = { lookalike = "best_send_hour", fallback_hour = 9 }
        recommend     = { slot = "digest", limit = 6, min_items = 3, skip_if_not_personal = true }
        max_hold_secs = 86400
        next          = "done"
      }
      done = { type = "exit" }
    }
  })
}
