package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Lookalikes (docs/lookalikes.md): the org's seeds, over /api/v1/lookalike/seeds.

func newLookalikeSeedResource() resource.Resource {
	return &docResource{
		typ: "lookalike_seed",
		desc: "A lookalike seed: the people new visitors are compared with, from a segment, audience, uploaded list or " +
			"predicate (at least 50 members), or the top share of people by a metric (source top_percentile with a definition). " +
			"It may carry an exclude group to be unlike and block weights of its own. A plan allows a number of custom seeds " +
			"(a further one is refused with 422 seed_limit). Use it in audiences as lookalike(\"<name>\", 90). Any change recreates it.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Seed name."},
			{tf: "source", api: "source", required: true, replace: true, desc: "segment, audience, list, predicate or top_percentile."},
			{tf: "ref", api: "ref", replace: true, desc: "Segment, audience or list id, or the predicate. Not for top_percentile, which takes definition."},
			{tf: "definition", api: "definition", kind: kJSON, writeOnly: true, replace: true, desc: "For top_percentile, JSON (use jsonencode): {metric = revenue, orders, aov or property, property = \"traits.<key>\" (with metric property), windowDays = 30 to 730 (365), percentile = 50 to 99 (90), within = an audience id}. {metric = \"revenue\"} is the top 10% by purchase revenue in the last 365 days. Not read back: changes made outside Terraform are not detected."},
			{tf: "exclude", api: "exclude", kind: kJSON, writeOnly: true, replace: true, desc: "A group to be unlike, JSON (use jsonencode): {source, ref} or {source = \"top_percentile\", definition = {...}}. The score is the similarity to the seed minus the similarity to this group; 50 or more members with a vector on each side. Not for unit group. Not read back."},
			{tf: "block_weights", api: "blockWeights", kind: kJSON, writeOnly: true, replace: true, desc: "Block weights for this seed only, JSON (use jsonencode), e.g. {A = 0.5, F = 0}; blocks left out keep the index's weight, and a block the index does not use cannot be raised. Not read back."},
			{tf: "unit", api: "unit", replace: true, def: "person", desc: "person (default) or group: a seed of groups from an audience of groups, finding similar groups."},
			{tf: "group_kind", api: "groupKind", replace: true, desc: "Kind of group; required when unit is group."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "lookalike/seeds", nil, "id", sv(v, "$id"))
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body, err := lookalikeSeedBody(v)
			if err != nil {
				return nil, err
			}
			var out vals
			err = c.Do(ctx, http.MethodPost, "lookalike/seeds", nil, body, &out)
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

// lookalikeSeedBody is the POST /lookalike/seeds body of the configured values: a top_percentile seed names a
// definition and no ref, every other source names a ref and no definition.
func lookalikeSeedBody(v vals) (vals, error) {
	switch v["source"] {
	case "segment", "audience", "list", "predicate", "top_percentile":
	default:
		return nil, fmt.Errorf("source must be segment, audience, list, predicate or top_percentile, got %v", v["source"])
	}
	body := vals{"name": v["name"], "source": v["source"]}
	if v["source"] == "top_percentile" {
		if v["definition"] == nil || v["ref"] != nil {
			return nil, fmt.Errorf("a top_percentile seed takes definition and no ref")
		}
		body["definition"] = v["definition"]
	} else {
		if v["ref"] == nil || v["definition"] != nil {
			return nil, fmt.Errorf("a %v seed takes ref and no definition", v["source"])
		}
		body["ref"] = v["ref"]
	}
	for _, k := range []string{"exclude", "blockWeights"} {
		if v[k] != nil {
			body[k] = v[k]
		}
	}
	if u := sv(v, "unit"); u != "" {
		body["unit"] = u
	}
	if k := sv(v, "groupKind"); k != "" {
		body["groupKind"] = k
	}
	return body, nil
}
