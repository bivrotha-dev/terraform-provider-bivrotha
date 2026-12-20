resource "bivrotha_profile_change_settings" "this" {
  score_move_mode        = "band"
  score_delta            = 0.1
  score_percentile_delta = 10
  interest_threshold     = 0.5
  interest_rules = jsonencode([
    { prefix = "private/size/", threshold = null },
    { prefix = "private/brand/", threshold = 0.3 },
  ])
  kinds_disabled = jsonencode(["interest_dropped"])
  models = jsonencode({
    churn = { scoreDelta = 0.05, bands = [0.3, 0.7] }
  })
}
