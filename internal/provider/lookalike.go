package provider

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Lookalikes (docs/lookalikes.md): the org's lookalike settings and its seeds, over /api/v1/lookalike.

// lookalikeKFloor is the privacy floor the API and the engine enforce: below it is rejected, never clamped.
const lookalikeKFloor, lookalikeKMax = 50, 1000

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
	for _, f := range []string{"outcomes", "blockWeights"} {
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
			"Destroy restores the defaults (k 50, 30 days, no network, DP off on site scope).",
		fields: []field{
			{tf: "k", api: "k", kind: kNumber, def: 50.0, desc: "Neighbours per query, 50 to 1000."},
			{tf: "horizon_days", api: "horizonDays", kind: kNumber, def: 30.0, desc: "Days after a neighbour's as-of time its outcomes count, 7 to 180."},
			{tf: "outcomes", api: "outcomes", kind: kStrings, desc: "Outcomes computed (conversion, aov, categories, next_items, ...); unset = all."},
			{tf: "network_opt_in", api: "networkOptIn", kind: kBool, def: false, desc: "Contribute to and query the network index (org sharing mode network or collab)."},
			{tf: "block_weights", api: "blockWeights", kind: kJSON, desc: "JSON object of embedding block weights, e.g. jsonencode({A = 0.35, F = 0.12})."},
			{tf: "dp_epsilon", api: "dpEpsilon", kind: kNumber, desc: "Laplace noise budget per site-scope query; unset = off (network scope is always noised)."},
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
			return put(ctx, c, vals{"k": lookalikeKFloor, "horizonDays": 30, "networkOptIn": false, "dpEpsilon": nil})
		},
	}
}

func newLookalikeSeedResource() resource.Resource {
	return &docResource{
		typ: "lookalike_seed",
		desc: "A lookalike seed: the people new visitors are compared with, from a segment, audience, uploaded list or " +
			"predicate (at least 50 members). Use it in audiences as lookalike(\"<name>\", 90). Any change recreates it.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Seed name."},
			{tf: "source", api: "source", required: true, replace: true, desc: "segment, audience, list or predicate."},
			{tf: "ref", api: "ref", required: true, replace: true, desc: "Segment, audience or list id, or the predicate."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "lookalike/seeds", nil, "id", sv(v, "$id"))
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			switch v["source"] {
			case "segment", "audience", "list", "predicate":
			default:
				return nil, fmt.Errorf("source must be segment, audience, list or predicate, got %v", v["source"])
			}
			var out vals
			err := c.Do(ctx, http.MethodPost, "lookalike/seeds", nil, vals{"name": v["name"], "source": v["source"], "ref": v["ref"]}, &out)
			if err == nil && (out == nil || out["id"] == nil) {
				err = fmt.Errorf("lookalike seed created but the API returned no id")
			}
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "lookalike/seeds/"+url.PathEscape(sv(v, "$id")), nil, nil, nil)
		},
	}
}
