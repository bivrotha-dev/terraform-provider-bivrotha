package provider

import (
	"context"
	"net/http"
	"strings"
	"sync"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// analyticsDimensionMu serializes the read-modify-write of every bivrotha_analytics_dimension: the API
// replaces the whole set, and Terraform applies independent resources in parallel.
var analyticsDimensionMu sync.Mutex

type dimensionPair struct {
	Event string `json:"event"`
	Path  string `json:"path"`
}

// dimensionID is the import id: "<event>:<path>" (a path holds no colon, so the last one splits them).
func dimensionID(event, path string) string { return event + ":" + path }

func splitDimensionID(id string) vals {
	i := strings.LastIndex(id, ":")
	if i < 0 {
		return vals{"event": "*", "path": id}
	}
	return vals{"event": id[:i], "path": id[i+1:]}
}

func readDimensions(ctx context.Context, c *Client) ([]dimensionPair, error) {
	var out struct {
		Dimensions []dimensionPair `json:"dimensions"`
	}
	if err := c.Do(ctx, http.MethodGet, "analytics/dimensions", q("orgId", c.Org), nil, &out); err != nil {
		return nil, err
	}
	return out.Dimensions, nil
}

func putDimensions(ctx context.Context, c *Client, list []dimensionPair) error {
	body := make([]any, 0, len(list))
	for _, d := range list {
		body = append(body, map[string]any{"event": d.Event, "path": d.Path})
	}
	return c.Do(ctx, http.MethodPut, "analytics/dimensions", q("orgId", c.Org), vals{"dimensions": body}, nil)
}

// withDimension returns list with pair present (add) or absent (not add), and whether that changed it.
func withDimension(list []dimensionPair, pair dimensionPair, add bool) ([]dimensionPair, bool) {
	out := make([]dimensionPair, 0, len(list)+1)
	found := false
	for _, d := range list {
		if d == pair {
			found = true
			if !add {
				continue
			}
		}
		out = append(out, d)
	}
	if add && !found {
		return append(out, pair), true
	}
	return out, add != found
}

// newAnalyticsDimensionResource: one attribute path kept on every stored event (AJ-92), for a team that
// declares dimensions next to the code that sends them. The API replaces the whole set, so this resource reads
// the set, adds or removes its own pair and writes it back; the other pairs stay as they are.
func newAnalyticsDimensionResource() resource.Resource {
	pair := func(v vals) dimensionPair { return dimensionPair{Event: sv(v, "event"), Path: sv(v, "path")} }
	return &docResource{
		typ: "analytics_dimension",
		desc: "One attribute path kept on every stored event as an analytics dimension (AJ-92): an event name " +
			"(default `*`, every event) and a path of 1 to 4 keys joined by a dot (`item.category`), read in analytics " +
			"as `attr.<path>`. Other dimensions of the org are left as they are, so declare dimensions either with " +
			"this resource, one per path, or with `bivrotha_analytics_dimensions`, the whole list, not both: the " +
			"list resource would remove the paths this one declares. Destroy stops keeping the path on new events " +
			"(values already stored stay). Needs schemas.manage.",
		fields: []field{
			{tf: "event", api: "event", def: "*", replace: true, desc: "The event name the path is kept on; `*` is every event."},
			{tf: "path", api: "path", required: true, replace: true, desc: "The attribute path, 1 to 4 keys joined by a dot, e.g. `item.category`."},
		},
		id:     func(v vals) string { return dimensionID(sv(v, "event"), sv(v, "path")) },
		fromID: splitDimensionID,
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			list, err := readDimensions(ctx, c)
			if err != nil {
				return nil, err
			}
			want := pair(v)
			for _, d := range list {
				if d == want {
					return vals{"event": d.Event, "path": d.Path}, nil
				}
			}
			return nil, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			analyticsDimensionMu.Lock()
			defer analyticsDimensionMu.Unlock()
			list, err := readDimensions(ctx, c)
			if err != nil {
				return nil, err
			}
			if next, changed := withDimension(list, pair(v), true); changed {
				if err := putDimensions(ctx, c, next); err != nil {
					return nil, err
				}
			}
			return vals{"event": sv(v, "event"), "path": sv(v, "path")}, nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			analyticsDimensionMu.Lock()
			defer analyticsDimensionMu.Unlock()
			list, err := readDimensions(ctx, c)
			if err != nil {
				return err
			}
			if next, changed := withDimension(list, pair(v), false); changed {
				return putDimensions(ctx, c, next)
			}
			return nil
		},
	}
}
