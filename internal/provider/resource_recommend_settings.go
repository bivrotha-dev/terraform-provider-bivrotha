package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// signalConsumers are the three consumers of a signal weight (MK-45).
var signalConsumers = []string{"taste", "popularity", "learned"}

// newRecommendSettingsResource: the org's signal weights (MK-45), one per org.
func newRecommendSettingsResource() resource.Resource {
	return &docResource{
		typ: "recommend_settings",
		desc: "The org's recommendation settings (one per org): how much each event counts toward taste, " +
			"popularity and the learned model (signal weights), the default size system and the popularity " +
			"half-life. An entry left out has its published default. Destroy puts every entry back to its default.",
		fields: []field{
			{tf: "signal_weights", api: "signalWeights", kind: kJSON, desc: "Consumer (taste, popularity, learned) -> " +
				"event (item_viewed, item_shared, item_saved, item_added, offer_made, bid_placed, purchase) -> weight " +
				"0 to 20. List only what the org changes; use jsonencode."},
			{tf: "size_system", api: "sizeSystem", desc: "The org's default size system."},
			{tf: "half_life_days", api: "halfLifeDays", kind: kNumber, desc: "Half-life of popularity and co-visit counts in days, 1 to 365 (default 7)."},
			{tf: "impression_memory", api: "impressionMemory", kind: kBool, desc: "Keep, per person and item, how often an item was shown and whether it was clicked, for 30 days, so a slot's rules.fatigue works (RC-68). Default false; turning it off deletes what was kept."},
		},
		id: func(vals) string { return "recommend_settings" },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r vals
			if err := c.Do(ctx, http.MethodGet, "recommend/settings", nil, nil, &r); err != nil {
				return nil, err
			}
			out := vals{"signalWeights": changedWeights(r, v["signalWeights"])}
			if r["sizeSystem"] != nil {
				out["sizeSystem"] = r["sizeSystem"]
			}
			if r["halfLifeDays"] != nil {
				out["halfLifeDays"] = r["halfLifeDays"]
			}
			if r["impressionMemory"] != nil {
				out["impressionMemory"] = r["impressionMemory"]
			}
			return out, nil
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			body := vals{
				"orgId":         c.Org,
				"signalWeights": weightsPut(v["signalWeights"], prior["signalWeights"]),
				"sizeSystem":    v["sizeSystem"],
				"halfLifeDays":  v["halfLifeDays"],
			}
			// the memory is switched only by a config that names it: leaving it out leaves it as it is
			if v["impressionMemory"] != nil {
				body["impressionMemory"] = v["impressionMemory"]
			}
			return nil, c.Do(ctx, http.MethodPut, "recommend/settings", nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			body := vals{
				"orgId":         c.Org,
				"signalWeights": weightsPut(nil, v["signalWeights"]),
				"sizeSystem":    nil,
				"halfLifeDays":  nil,
			}
			if v["impressionMemory"] != nil {
				body["impressionMemory"] = false
			}
			return c.Do(ctx, http.MethodPut, "recommend/settings", nil, body, nil)
		},
	}
}

// asTable reads consumer -> event -> weight from a decoded JSON document (anything else is empty).
func asTable(x any) map[string]map[string]any {
	out := map[string]map[string]any{}
	top, _ := x.(map[string]any)
	for c, t := range top {
		if m, ok := t.(map[string]any); ok {
			out[c] = m
		}
	}
	return out
}

// changedWeights is what the org changed in GET /recommend/settings: the entries whose weight is not
// the published default, plus the entries the saved state (the config) names, so a config that spells
// a default out reads back without a diff.
func changedWeights(r vals, named any) map[string]any {
	eff, def, want := asTable(r["signalWeights"]), asTable(r["defaults"]), asTable(named)
	out := map[string]any{}
	for _, c := range signalConsumers {
		t := map[string]any{}
		for e, w := range eff[c] {
			if _, ok := want[c][e]; ok || def[c][e] != w {
				t[e] = w
			}
		}
		if len(t) > 0 {
			out[c] = t
		}
	}
	return out
}

// weightsPut is the body's signalWeights: every entry of want as given, and null for every entry the
// prior state had and want drops, so PUT's per-entry merge ends in exactly want.
func weightsPut(want, prior any) map[string]any {
	w, p := asTable(want), asTable(prior)
	out := map[string]any{}
	for _, c := range signalConsumers {
		t := map[string]any{}
		for e, x := range w[c] {
			t[e] = x
		}
		for e := range p[c] {
			if _, ok := t[e]; !ok {
				t[e] = nil
			}
		}
		if len(t) > 0 {
			out[c] = t
		}
	}
	return out
}
