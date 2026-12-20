package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// profileChangeDefaults are what the API answers for an org that never saved the settings (PF-94).
var profileChangeDefaults = vals{
	"interestThreshold":    0.5,
	"scoreDelta":           0.1,
	"scoreMoveMode":        "delta",
	"scorePercentileDelta": 10.0,
}

// newProfileChangeSettingsResource: what makes the profile change feed record a change, one per org.
func newProfileChangeSettingsResource() resource.Resource {
	return &docResource{
		typ: "profile_change_settings",
		desc: "What makes the profile change feed record a change (one per org). score_moved fires for a " +
			"person's first score, then by score_move_mode: delta (the score moved by score_delta), band " +
			"(the percentile band changed) or percentile (the percentile moved by score_percentile_delta " +
			"points); models gives single models their own rule. A field left out has its default. Destroy puts every field back to its default.",
		fields: []field{
			{tf: "score_move_mode", api: "scoreMoveMode", def: "delta", desc: "delta, band or percentile."},
			{tf: "score_delta", api: "scoreDelta", kind: kNumber, def: 0.1, desc: "Mode delta: the score moved by at least this much, above 0 and at most 1."},
			{tf: "score_percentile_delta", api: "scorePercentileDelta", kind: kNumber, def: 10.0, desc: "Mode percentile: points of percentile, above 0 and at most 100."},
			{tf: "interest_threshold", api: "interestThreshold", kind: kNumber, def: 0.5, desc: "An interest crossing it upwards records interest_crossed, above 0 and at most 1."},
			{tf: "interest_rules", api: "interestRules", kind: kJSON, desc: "JSON list of thresholds by node-id prefix, [{\"prefix\": \"private/size/\", \"threshold\": null}, {\"prefix\": \"private/brand/\", \"threshold\": 0.3}]: the longest matching prefix decides, no match uses interest_threshold, a null threshold never records the node (up to 100). Omit for none."},
			{tf: "kinds_disabled", api: "kindsDisabled", kind: kJSON, desc: "JSON list of change kinds the org does not record at all, [\"interest_dropped\"]. Omit to record every kind."},
			{tf: "score_deltas", api: "scoreDeltas", kind: kJSON, desc: "JSON object of model name to score delta, {\"churn\": 0.05}: the shorthand for models.<name>.scoreDelta, merged into models (their bands are kept)."},
			{tf: "models", api: "models", kind: kJSON, desc: "JSON object of per-model rules by model name, {\"churn\": {\"scoreDelta\": 0.05, \"bands\": [0.3, 0.7]}}: scoreDelta is the move that records a change for that model (else score_delta), bands are 1 to 4 ascending cut values and also record a change whenever the score crosses one (the change names fromBand and toBand). Every name must be an active model. Omit for no per-model rules (an applied map is removed)."},
		},
		id: func(vals) string { return "profile_change_settings" },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r vals
			if err := c.Do(ctx, http.MethodGet, "profiles/changes/settings", nil, nil, &r); err != nil {
				return nil, err
			}
			return r, nil
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			body := vals{"orgId": c.Org, "models": vals{}, "interestRules": []any{}, "kindsDisabled": []any{}}
			for _, k := range []string{"interestRules", "kindsDisabled", "scoreDeltas"} {
				if x, ok := v[k]; ok && x != nil {
					body[k] = x
				}
			}
			for k, d := range profileChangeDefaults {
				if x, ok := v[k]; ok && x != nil {
					body[k] = x
				} else {
					body[k] = d
				}
			}
			if x, ok := v["models"]; ok && x != nil {
				body["models"] = x
			}
			return nil, c.Do(ctx, http.MethodPut, "profiles/changes/settings", nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			body := vals{"orgId": c.Org, "models": vals{}, "interestRules": []any{}, "kindsDisabled": []any{}}
			for k, d := range profileChangeDefaults {
				body[k] = d
			}
			return c.Do(ctx, http.MethodPut, "profiles/changes/settings", nil, body, nil)
		},
	}
}
