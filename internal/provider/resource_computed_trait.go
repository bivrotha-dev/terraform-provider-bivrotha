package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newComputedTraitResource() resource.Resource {
	return &docResource{
		typ:  "computed_trait",
		desc: "A computed trait (PRO-11): a counter or aggregate over events, returned on the profile.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Trait name (^[a-z][a-z0-9_]{0,63}$)."},
			{tf: "event", api: "event", desc: "Event name; required except for a ratio and a completeness set."},
			{tf: "where", api: "where", kind: kJSON, def: "[]", desc: "JSON list of {path, op, value}."},
			{tf: "field", api: "property", desc: "Event field aggregated (needed except for count and last_at)."},
			{tf: "agg", api: "agg", required: true, desc: "Aggregate (count, sum, avg, min, max, last, last_at, ...)."},
			{tf: "window_days", api: "windowDays", kind: kNumber, desc: "Window, 1-366 days; 0 is the lifetime total (not for unique_count, most_frequent, top_k). Required except for a ratio and a completeness set."},
			{tf: "group_by", api: "groupBy", desc: "count, sum, avg, min, max or most_frequent per value of this event field; read one key as the trait <name>.<key>."},
			{tf: "max_keys", api: "maxKeys", kind: kNumber, desc: "Keys kept with group_by, 1-50 (default 20); the rest add up under _other."},
			{tf: "k", api: "k", kind: kNumber, desc: "top_k: how many values it reports, 1-20 (default 5)."},
			{tf: "ratio", api: "ratio", kind: kJSON, desc: "agg ratio only: JSON {numerator, denominator}, the names of two other traits (per key when both have the same group_by)."},
			{tf: "currency", api: "currency", desc: "sum, avg, min, max, first or last over an amount: keep only amounts in this currency (ISO 4217, upper case). Without it the value exists only while every event in the window has one currency."},
			{tf: "convert", api: "convert", kind: kBool, desc: "With currency: convert amounts in other currencies at the stored rates (approximate)."},
			{tf: "unit", api: "unit", def: "person", desc: "What is counted: person (default) or group, the events that name a group (groupId), kept in the group's own profile."},
			{tf: "group_kind", api: "groupKind", desc: "Kind of group; required when unit is group (^[a-z][a-z0-9_]{0,31}$)."},
			{tf: "notify", api: "notify", kind: kJSON, desc: "JSON list of {op, value} (op gte or lte, at most 8): the thresholds at which the trait writes a computed_crossed change. A number aggregate only."},
		},
		id:     func(v vals) string { return sv(v, "name") },
		fromID: func(id string) vals { return vals{"name": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "computed-traits", nil, "name", sv(v, "name"))
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			return nil, c.Do(ctx, http.MethodPut, "computed-traits", nil, without(v), nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "computed-traits", q("name", sv(v, "name")), nil, nil)
		},
	}
}
