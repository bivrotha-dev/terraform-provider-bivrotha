package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newRecommendationSlotResource() resource.Resource {
	put := func(ctx context.Context, c *Client, v vals) (vals, error) {
		return nil, c.Do(ctx, http.MethodPut, "catalogs/slots", nil, without(v), nil)
	}
	return &docResource{
		typ:  "recommendation_slot",
		desc: "A named recommendation slot (REC-4): catalog, strategy, filters, rules and an optional experiment flag.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Slot name."},
			{tf: "catalog", api: "catalog", required: true, desc: "Catalog name."},
			{tf: "strategy", api: "strategy", def: "for_you", desc: "Default strategy."},
			{tf: "filters", api: "filters", kind: kJSON, def: "{}", desc: "Filters as JSON (use jsonencode)."},
			{tf: "rules", api: "rules", kind: kJSON, def: "{}", desc: "Merchandising rules as JSON: pin, boost, bury, diversity. A boost or bury entry may carry op eq (default), lt or gt; lt and gt compare numerically on sell_score, price or stock."},
			{tf: "preferences", api: "preferences", kind: kJSON, def: "{}", desc: "Rules for stated preference keys as JSON (use jsonencode): {brand = {mode = \"lift\", weight = 1}, condition = {mode = \"filter\"}}. Modes off, lift (weight 0-5, default 0.5) and filter; a request's own preferences win per key."},
			{tf: "limit", api: "limit", kind: kNumber, def: float64(10), desc: "Items returned, 1-100."},
			{tf: "flag_key", api: "flagKey", desc: "Flag whose variants pick the strategy."},
			{tf: "timeout_ms", api: "timeoutMs", kind: kNumber, desc: "Default deadline in milliseconds, 20-5000: past it the call answers with the non-personal fallback. A request's own timeoutMs wins. Unset = no slot deadline; it is cleared on apply when removed from the config."},
			{tf: "variant_strategies", api: "variantStrategies", kind: kJSON, def: "{}", desc: "Variant key -> strategy, as JSON."},
		},
		id:     func(v vals) string { return sv(v, "name") },
		fromID: func(id string) vals { return vals{"name": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "catalogs/slots", nil, "name", sv(v, "name"))
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) { return put(ctx, c, v) },
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "catalogs/slots", q("name", sv(v, "name")), nil, nil)
		},
	}
}
