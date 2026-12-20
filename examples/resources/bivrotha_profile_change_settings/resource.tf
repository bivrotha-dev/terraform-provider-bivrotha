resource "bivrotha_profile_change_settings" "this" {
  score_move_mode        = "band"
  score_delta            = 0.1
  score_percentile_delta = 10
  interest_threshold     = 0.5
  models = jsonencode({
    churn = { scoreDelta = 0.05, bands = [0.3, 0.7] }
  })
}
