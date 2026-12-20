package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// interestSettingsDefaults are what the API answers for an org that never saved the settings (PF-33, PF-34, PF-37).
var interestSettingsDefaults = vals{
	"defaultEventWeight":         1.0,
	"defaultPrivateHalfLifeDays": 90.0,
	"defaultAfterPurchase":       "boost",
}

// interestSettingsDocs are the JSON fields: null in the merge-patch puts one back to its default.
var interestSettingsDocs = []string{"eventWeights", "halfLifeDays", "purchaseEvents", "afterPurchase", "interestAttributes"}

// interestSettingsBody is the PUT body: every field set in the configuration, every other one null (its default),
// and in the two maps every stored key the configuration does not name set to null (merge-patch removes it).
func interestSettingsBody(v vals, stored vals) vals {
	body := vals{}
	for k, d := range interestSettingsDefaults {
		if x, ok := v[k]; ok && x != nil {
			body[k] = x
		} else {
			body[k] = d
		}
	}
	for _, k := range interestSettingsDocs {
		x, ok := v[k]
		if !ok || x == nil {
			body[k] = nil
			x = nil
		} else {
			body[k] = x
		}
		if k == "eventWeights" || k == "halfLifeDays" {
			merged := vals{}
			if had, ok := stored[k].(map[string]any); ok {
				for name := range had {
					merged[name] = nil
				}
			}
			if want, ok := x.(map[string]any); ok {
				for name, w := range want {
					merged[name] = w
				}
			}
			body[k] = merged
		}
	}
	return body
}

// newInterestSettingsResource: how the org's interests are built, one per org (PUT /interests/settings).
func newInterestSettingsResource() resource.Resource {
	put := func(ctx context.Context, c *Client, v vals) error {
		var stored vals
		if err := c.Do(ctx, http.MethodGet, "interests/settings", q("orgId", c.Org), nil, &stored); err != nil {
			return err
		}
		return c.Do(ctx, http.MethodPut, "interests/settings", q("orgId", c.Org), interestSettingsBody(v, stored), nil)
	}
	return &docResource{
		typ: "interest_settings",
		desc: "How the org's interests are built (one per org): how much each event adds (event_weights), how fast a " +
			"private interest fades (half_life_days), what a purchase does to an interest (after_purchase) and the event " +
			"attributes that become private interest kinds (interest_attributes). A score is min(1, sum of weight x " +
			"0.5^(age / half-life)). A field left out has its default. Destroy puts every field back to its default.",
		fields: []field{
			{tf: "event_weights", api: "eventWeights", kind: kJSON, desc: "JSON object of event name to weight, 0 to 20 ({\"offer_made\": 5, \"item_viewed\": 1}); 0 builds no interest, a name not listed counts default_event_weight."},
			{tf: "default_event_weight", api: "defaultEventWeight", kind: kNumber, def: 1.0, desc: "Weight of an event name event_weights does not list, 0 to 20."},
			{tf: "half_life_days", api: "halfLifeDays", kind: kJSON, desc: "JSON object of private interest kind to half-life in days, 1 to 3650 ({\"brand\": 120, \"era\": 365})."},
			{tf: "default_private_half_life_days", api: "defaultPrivateHalfLifeDays", kind: kNumber, def: 90.0, desc: "Half-life in days of a private kind half_life_days does not list, 1 to 3650."},
			{tf: "purchase_events", api: "purchaseEvents", kind: kJSON, desc: "JSON list of event names that are a purchase (1 to 20; default [\"purchase\"])."},
			{tf: "after_purchase", api: "afterPurchase", kind: kJSON, desc: "JSON list of what a purchase does to an interest, [{\"node\": \"private/category/coat\", \"mode\": \"satisfied\", \"days\": 30}]: mode is boost (times boost, 1 to 20), neutral (no signal) or satisfied (the interest is left out of recommendations for days, 1 to 365). Up to 200 rules."},
			{tf: "default_after_purchase", api: "defaultAfterPurchase", def: "boost", desc: "boost or neutral: what a purchase does to an interest after_purchase does not list."},
			{tf: "interest_attributes", api: "interestAttributes", kind: kJSON, desc: "JSON list of the event attributes that become private interests, [{\"attribute\": \"era\"}, {\"attribute\": \"price\", \"bands\": [25, 75]}] (at most 12; default category and brand). `size` and sensitive terms are refused. A property can set its own list."},
		},
		id: func(vals) string { return "interest_settings" },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r vals
			if err := c.Do(ctx, http.MethodGet, "interests/settings", q("orgId", c.Org), nil, &r); err != nil {
				return nil, err
			}
			return r, nil
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			return nil, put(ctx, c, v)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return put(ctx, c, vals{})
		},
	}
}
