package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Value maps (MK-52): your values of one field mapped to public taxonomy nodes, over
// /api/v1/mappings/values. One resource is one field's whole map: apply replaces what the field held,
// destroy removes every entry.

const mappingValuesPerCall = 5000

func mappingValuesQuery(v vals) url.Values {
	f := q("field", sv(v, "field"))
	if e := sv(v, "eventName"); e != "" {
		f.Set("eventName", e)
	}
	return f
}

// mappingValuesRead pages through every entry of the field: value -> node.
func mappingValuesRead(ctx context.Context, c *Client, v vals) (map[string]any, error) {
	out := map[string]any{}
	cursor := ""
	for {
		query := mappingValuesQuery(v)
		query.Set("limit", "1000")
		if cursor != "" {
			query.Set("cursor", cursor)
		}
		var page struct {
			Items []struct {
				Value string `json:"value"`
				Node  string `json:"node"`
			} `json:"items"`
			NextCursor *string `json:"nextCursor"`
		}
		if err := c.Do(ctx, http.MethodGet, "mappings/values", query, nil, &page); err != nil {
			return nil, err
		}
		for _, it := range page.Items {
			out[it.Value] = it.Node
		}
		if page.NextCursor == nil || *page.NextCursor == "" {
			return out, nil
		}
		cursor = *page.NextCursor
	}
}

// mappingValuesPut sends entries in calls of at most mappingValuesPerCall; the first call replaces
// the field's map when replace is set.
func mappingValuesPut(ctx context.Context, c *Client, v vals, entries map[string]any, replace bool) error {
	keys := make([]string, 0, len(entries))
	for k := range entries {
		keys = append(keys, k)
	}
	for at := 0; at == 0 || at < len(keys); at += mappingValuesPerCall {
		end := min(at+mappingValuesPerCall, len(keys))
		chunk := map[string]any{}
		for _, k := range keys[at:end] {
			chunk[k] = entries[k]
		}
		mode := "merge"
		if replace && at == 0 {
			mode = "replace"
		}
		body := vals{"field": v["field"], "map": chunk, "mode": mode}
		if e := sv(v, "eventName"); e != "" {
			body["eventName"] = e
		}
		if len(chunk) == 0 {
			continue
		}
		if err := c.Do(ctx, http.MethodPut, "mappings/values", nil, body, nil); err != nil {
			return err
		}
	}
	return nil
}

func newMappingValuesResource() resource.Resource {
	return &docResource{
		typ: "mapping_values",
		desc: "The value map of one field: your values mapped to public taxonomy nodes (up to 5000), so events " +
			"and catalog items become interests. With `event_name` the field is an attribute of that event; " +
			"without it, a catalog item field (`category` or `brand`). Values are compared without case, " +
			"spacing or punctuation. Apply replaces the map the field held; destroy removes every entry.",
		fields: []field{
			{tf: "event_name", api: "eventName", replace: true, desc: "The event the field belongs to. Unset: a catalog item field."},
			{tf: "field", api: "field", required: true, replace: true, desc: "The attribute: category, or a JSON pointer such as /product/type; with no event_name, category or brand."},
			{tf: "map", api: "map", kind: kJSON, required: true, desc: "JSON object (use jsonencode) of your value to a taxonomy node id, up to 5000 entries."},
		},
		id: func(v vals) string { return sv(v, "eventName") + "|" + strings.TrimPrefix(sv(v, "field"), "/") },
		fromID: func(id string) vals {
			e, f, _ := strings.Cut(id, "|")
			v := vals{"field": f}
			if e != "" {
				v["eventName"] = e
			}
			return v
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			m, err := mappingValuesRead(ctx, c, v)
			if err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			if len(m) == 0 {
				return nil, nil
			}
			return vals{"eventName": v["eventName"], "field": v["field"], "map": m}, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			m, ok := v["map"].(map[string]any)
			if !ok || len(m) == 0 {
				return nil, fmt.Errorf("mapping_values %s: map must be a non-empty JSON object", sv(v, "field"))
			}
			if err := mappingValuesPut(ctx, c, v, m, true); err != nil {
				return nil, err
			}
			return vals{"eventName": v["eventName"], "field": v["field"], "map": m}, nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			live, err := mappingValuesRead(ctx, c, v)
			if err != nil {
				return err
			}
			gone := map[string]any{}
			for k := range live {
				gone[k] = nil
			}
			return mappingValuesPut(ctx, c, v, gone, false)
		},
	}
}
