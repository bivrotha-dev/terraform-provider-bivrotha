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
			{tf: "primary_metric", api: "primaryMetric", required: true, desc: "Event name; conversion = did it after first exposure. For unit item also a ready-made metric name (favorite_rate, view_to_offer_rate, views_per_day, offers_per_day, sale)."},
			{tf: "hypothesis", api: "hypothesis", def: "", desc: "What you expect and why."},
			{tf: "guardrails", api: "guardrails", kind: kJSON, def: "[]", desc: "JSON list of {event, max_drop_pct} (use jsonencode)."},
			{tf: "control_variant", api: "controlVariant", desc: "Control variant (default: the flag's default_variant)."},
			{tf: "baseline_rate", api: "baselineRate", kind: kNumber, def: 0.1, desc: "Expected control conversion rate, 0-1."},
			{tf: "min_detectable_effect", api: "minDetectableEffect", kind: kNumber, def: 0.1, desc: "Relative lift to detect (0.1 = +10%)."},
			{tf: "alpha", api: "alpha", kind: kNumber, def: 0.05, desc: "Significance level."},
			{tf: "power", api: "power", kind: kNumber, def: 0.8, desc: "Statistical power."},
			{tf: "auto_rollback", api: "autoRollback", kind: kBool, def: true, desc: "Roll back when a guardrail drops. Unit item has no guardrails: set it to false."},
			{tf: "unit", api: "unit", desc: "What is counted: subject (default) or item (a catalog item, MK-37)."},
			{tf: "design", api: "design", desc: "Unit item: split (default; every item gets one variant) or sequential (the variants run one after the other, needs schedule)."},
			{tf: "item_key", api: "itemKey", desc: "Unit item: event attribute that carries the item id (default item_id)."},
			{tf: "exposure_event", api: "exposureEvent", desc: "Unit item: event that is one exposure of an item (default item_viewed)."},
			{tf: "metrics", api: "metrics", kind: kJSON, desc: "Unit item: JSON list of further metrics, each a ready-made name or {name, event, per} with per exposure, item or item_day (use jsonencode; at most 8)."},
			{tf: "item_scope", api: "itemScope", kind: kJSON, desc: "Unit item: JSON {ids} (up to 10000) or at least one of catalog, owner, category, brand; comparison names the items that show the time trend of a sequential design (use jsonencode)."},
			{tf: "schedule", api: "schedule", kind: kJSON, desc: "Sequential design: JSON list of {variant, startAt, endAt}, one period per variant of the flag, not overlapping (use jsonencode)."},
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
