---
page_title: "bivrotha_profile_change_settings Resource - bivrotha"
subcategory: ""
---

# bivrotha_profile_change_settings (Resource)

What makes the profile change feed record a change (one per org). score_moved fires for a person's first score, then by score_move_mode: delta (the score moved by score_delta), band (the percentile band changed) or percentile (the percentile moved by score_percentile_delta points); models gives single models their own rule. A field left out has its default. Destroy puts every field back to its default.
API: GET/PUT `/api/v1/profiles/changes/settings`.

Import with the fixed id `profile_change_settings`.

## Example Usage

```terraform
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
```

## Schema

- `score_move_mode` (String) delta, band or percentile.
- `score_delta` (Number) Mode delta: the score moved by at least this much, above 0 and at most 1.
- `score_percentile_delta` (Number) Mode percentile: points of percentile, above 0 and at most 100.
- `interest_threshold` (Number) An interest crossing it upwards records interest_crossed, above 0 and at most 1.
- `interest_rules` (String) JSON list of thresholds by node-id prefix, [{"prefix": "private/size/", "threshold": null}, {"prefix": "private/brand/", "threshold": 0.3}]: the longest matching prefix decides, no match uses interest_threshold, a null threshold never records the node (up to 100). Omit for none.
- `kinds_disabled` (String) JSON list of change kinds the org does not record at all, ["interest_dropped"]. Omit to record every kind.
- `score_deltas` (String) JSON object of model name to score delta, {"churn": 0.05}: the shorthand for models.<name>.scoreDelta, merged into models (their bands are kept).
- `models` (String) JSON object of per-model rules by model name, {"churn": {"scoreDelta": 0.05, "bands": [0.3, 0.7]}}: scoreDelta is the move that records a change for that model (else score_delta), bands are 1 to 4 ascending cut values and also record a change whenever the score crosses one (the change names fromBand and toBand). Every name must be an active model. Omit for no per-model rules (an applied map is removed).
