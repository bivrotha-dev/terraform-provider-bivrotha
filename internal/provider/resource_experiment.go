package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newExperimentResource() resource.Resource {
	return &docResource{
		typ:  "experiment",
		desc: "An experiment on a flag (FLG-2). Design fields change in place only while it is a draft; start and stop it with the API or dashboard.",
		fields: []field{
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property id."},
			{tf: "flag_key", api: "flagKey", required: true, replace: true, desc: "Key of the flag whose variants are compared."},
			{tf: "name", api: "name", required: true, desc: "Experiment name."},
			{tf: "primary_metric", api: "primaryMetric", required: true, desc: "Event name; conversion = did it after first exposure."},
			{tf: "hypothesis", api: "hypothesis", def: "", desc: "What you expect and why."},
			{tf: "guardrails", api: "guardrails", kind: kJSON, def: "[]", desc: "JSON list of {event, max_drop_pct} (use jsonencode)."},
			{tf: "control_variant", api: "controlVariant", desc: "Control variant (default: the flag's default_variant)."},
			{tf: "baseline_rate", api: "baselineRate", kind: kNumber, def: 0.1, desc: "Expected control conversion rate, 0-1."},
			{tf: "min_detectable_effect", api: "minDetectableEffect", kind: kNumber, def: 0.1, desc: "Relative lift to detect (0.1 = +10%)."},
			{tf: "alpha", api: "alpha", kind: kNumber, def: 0.05, desc: "Significance level."},
			{tf: "power", api: "power", kind: kNumber, def: 0.8, desc: "Statistical power."},
			{tf: "auto_rollback", api: "autoRollback", kind: kBool, def: true, desc: "Roll back when a guardrail drops."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "experiments", nil, "id", sv(v, "$id"))
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			var out vals
			if prior == nil {
				err := c.Do(ctx, http.MethodPost, "experiments", nil, without(v), &out)
				return out, err
			}
			err := c.Do(ctx, http.MethodPatch, "experiments/"+sv(prior, "$id"), nil, without(v, "propertyId", "flagKey"), &out)
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "experiments/"+sv(v, "$id"), nil, nil, nil)
		},
	}
}
