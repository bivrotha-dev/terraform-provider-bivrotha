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
			{tf: "event", api: "event", required: true, desc: "Event name."},
			{tf: "where", api: "where", kind: kJSON, def: "[]", desc: "JSON list of {path, op, value}."},
			{tf: "field", api: "property", desc: "Event field aggregated (needed except for count and last_at)."},
			{tf: "agg", api: "agg", required: true, desc: "Aggregate (count, sum, avg, min, max, last, last_at, ...)."},
			{tf: "window_days", api: "windowDays", kind: kNumber, required: true, desc: "Window, 1-366 days."},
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
