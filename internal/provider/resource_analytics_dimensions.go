package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// analyticsDimensionsBody is the PUT body: the configuration is the whole truth, so a configuration with no
// dimensions (and destroy) sends the empty list, which stops every declared path being kept.
func analyticsDimensionsBody(v vals) vals {
	list, ok := v["dimensions"].([]any)
	if !ok || list == nil {
		list = []any{}
	}
	return vals{"dimensions": list}
}

// newAnalyticsDimensionsResource: the attribute paths kept on every stored event (AJ-92), one per org.
// The API replaces the whole set, so this is one resource for the list and not one per path.
func newAnalyticsDimensionsResource() resource.Resource {
	return &docResource{
		typ: "analytics_dimensions",
		desc: "The attribute paths kept on every stored event as analytics dimensions (AJ-92), one per org. Each entry is an " +
			"event name (default `*`, every event) and a path of 1 to 4 keys joined by a dot (`item.category`), read in " +
			"analytics as `attr.<path>`. Events keep up to 64 scalar attributes, the declared paths first; nothing is kept " +
			"for an event whose attributes fail the sensitivity scan. The list is the whole truth: a path left out stops " +
			"being kept on new events (values already stored stay), and destroy empties the list. Backfilling older " +
			"events is a separate call (POST /analytics/dimensions/backfill). Needs schemas.manage.",
		fields: []field{
			{tf: "dimensions", api: "dimensions", kind: kJSON, desc: "JSON list of declared dimensions, [{\"event\": \"listing_created\", \"path\": \"item.category\"}, {\"path\": \"plan\"}]; at most 64 per event name and 200 in all."},
		},
		id:     func(vals) string { return "analytics_dimensions" },
		fromID: func(string) vals { return vals{} },
		read: func(ctx context.Context, c *Client, _ vals) (vals, error) {
			var out struct {
				Dimensions []struct {
					Event string `json:"event"`
					Path  string `json:"path"`
				} `json:"dimensions"`
			}
			if err := c.Do(ctx, http.MethodGet, "analytics/dimensions", q("orgId", c.Org), nil, &out); err != nil {
				return nil, err
			}
			list := make([]any, 0, len(out.Dimensions))
			for _, d := range out.Dimensions {
				list = append(list, map[string]any{"event": d.Event, "path": d.Path})
			}
			return vals{"dimensions": list}, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			if err := c.Do(ctx, http.MethodPut, "analytics/dimensions", q("orgId", c.Org), analyticsDimensionsBody(v), nil); err != nil {
				return nil, err
			}
			return nil, nil
		},
		del: func(ctx context.Context, c *Client, _ vals) error {
			return c.Do(ctx, http.MethodPut, "analytics/dimensions", q("orgId", c.Org), analyticsDimensionsBody(vals{}), nil)
		},
	}
}
