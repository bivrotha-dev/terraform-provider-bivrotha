package provider

import (
	"context"
	"fmt"
	"math"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Lookalikes (docs/lookalikes.md): the org's lookalike settings, over /api/v1/lookalike.

// lookalikeKFloor is the privacy floor the API and the engine enforce: below it is rejected, never clamped.
const lookalikeKFloor, lookalikeKMax = 50, 1000

// lookalikePresets are the named block-weight sets (bv_lookalike::embed::PRESETS).
var lookalikePresets = map[string]bool{"balanced": true, "cold_start": true, "behaviour": true, "unique_inventory": true}

// lookalikeConfigBody validates the settings and builds the PUT body.
func lookalikeConfigBody(v vals) (vals, error) {
	k, _ := v["k"].(float64)
	if k != math.Trunc(k) || k < lookalikeKFloor || k > lookalikeKMax {
		return nil, fmt.Errorf("k must be a whole number in [%d, %d] (privacy floor), got %v", lookalikeKFloor, lookalikeKMax, v["k"])
	}
	h, _ := v["horizonDays"].(float64)
	if h != math.Trunc(h) || h < 7 || h > 180 {
		return nil, fmt.Errorf("horizon_days must be a whole number in [7, 180], got %v", v["horizonDays"])
	}
	body := vals{"k": int(k), "horizonDays": int(h), "networkOptIn": v["networkOptIn"] == true, "dpEpsilon": nil}
	if e, ok := v["dpEpsilon"].(float64); ok {
		if e <= 0 {
			return nil, fmt.Errorf("dp_epsilon must be > 0 (leave it unset to turn DP off on site scope)")
		}
		body["dpEpsilon"] = e
	}
	if v["blockWeights"] != nil && v["blockWeightsPreset"] != nil {
		return nil, fmt.Errorf("set block_weights or block_weights_preset, not both")
	}
	if p, ok := v["blockWeightsPreset"].(string); ok && !lookalikePresets[p] {
		return nil, fmt.Errorf("block_weights_preset must be one of balanced, cold_start, behaviour, unique_inventory, got %q", p)
	}
	if sc, ok := v["schema"].(string); ok && sc != "lk.v1" && sc != "lk.v2" {
		return nil, fmt.Errorf("schema must be lk.v1 or lk.v2, got %q", sc)
	}
	for _, f := range []string{"outcomes", "blockWeights", "blockWeightsPreset", "ltvStream", "schema"} {
		if x, ok := v[f]; ok && x != nil {
			body[f] = x
		}
	}
	return body, nil
}

func newLookalikeConfigResource() resource.Resource {
	put := func(ctx context.Context, c *Client, body vals) error {
		return c.Do(ctx, http.MethodPut, "lookalike/config", nil, body, nil)
	}
	return &docResource{
		typ: "lookalike_config",
		desc: "The org's lookalike settings (one per org): neighbours per query (k, never below 50), outcome horizon, " +
			"outcomes, network opt-in (needs sharing mode network or collab) and differential privacy. " +
			"Destroy restores the defaults (k 50, 30 days, no network, DP off on site scope, balanced block weights).",
		fields: []field{
			{tf: "k", api: "k", kind: kNumber, def: 50.0, desc: "Neighbours per query, 50 to 1000."},
			{tf: "horizon_days", api: "horizonDays", kind: kNumber, def: 30.0, desc: "Days after a neighbour's as-of time its outcomes count, 7 to 180."},
			{tf: "outcomes", api: "outcomes", kind: kStrings, desc: "Outcomes computed (conversion, aov, categories, next_items, next_attributes, price_band, condition, owners, engagement, attribute:attributes.<key> with at most 8 attribute: paths, ...); unset = all."},
			{tf: "network_opt_in", api: "networkOptIn", kind: kBool, def: false, desc: "Contribute to and query the network index (org sharing mode network or collab)."},
			{tf: "block_weights", api: "blockWeights", kind: kJSON, desc: "JSON object of embedding block weights A..F, each 0 to 1 and relative (only ratios matter), e.g. jsonencode({A = 0.35, B = 0.2, C = 0.15, D = 0.1, E = 0.08, F = 0.12}); give all six so it reads back equal. A change queues an index rebuild. Not with block_weights_preset."},
			{tf: "block_weights_preset", api: "blockWeightsPreset", kind: kString, desc: "A named weight set: balanced, cold_start, behaviour or unique_inventory. Not with block_weights."},
			{tf: "dp_epsilon", api: "dpEpsilon", kind: kNumber, desc: "Laplace noise budget per site-scope query; unset = off (network scope is always noised)."},
			{tf: "ltv_stream", api: "ltvStream", kind: kString, desc: "The revenue stream a customer's value is read from (best_customers seed, value features, lifetime-value quantiles): revenue (default), gmv, fees, tax, shipping, payout, refund, platform_revenue or credit. A stream is never added to another; a change queues an index rebuild."},
			{tf: "schema", api: "schema", kind: kString, desc: "The vector schema: lk.v1 (default) or lk.v2, which gives brands (64 slots, from 8), sizes, campaigns, countries and landing pages more slots so fewer values share one, at about 24% more storage per indexed profile (658 against 530 bytes). A change builds the new index beside the old one; answers switch when it is ready. Unset leaves the current schema. Destroy sets it back to lk.v1."},
		},
		id: func(vals) string { return "lookalike_config" },
		read: func(ctx context.Context, c *Client, _ vals) (vals, error) {
			var r vals
			return r, c.Do(ctx, http.MethodGet, "lookalike/config", nil, nil, &r)
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body, err := lookalikeConfigBody(v)
			if err != nil {
				return nil, err
			}
			return nil, put(ctx, c, body)
		},
		del: func(ctx context.Context, c *Client, _ vals) error {
			return put(ctx, c, vals{"k": lookalikeKFloor, "horizonDays": 30, "networkOptIn": false, "dpEpsilon": nil, "blockWeightsPreset": "balanced", "ltvStream": "revenue", "schema": "lk.v1"})
		},
	}
}
