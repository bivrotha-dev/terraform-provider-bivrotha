package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newPropertyConversionsResource() resource.Resource {
	return &docResource{
		typ:  "property_conversions",
		desc: "The events that count as a conversion for one property (MK-54), in order; one is primary (the first when none is marked). Attribution, time-to-convert, content, experiments, journeys, lookalike outcomes and the benchmark read it. A change rewrites the stored conversions of the last 90 days. Destroy returns the property to the built-in events (purchase, order_completed, checkout_completed, conversion).",
		fields: []field{
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property id."},
			{tf: "conversions", api: "conversions", kind: kJSON, required: true, desc: "The list as JSON (use jsonencode): [{event, valueAttr?, primary?}], 1-20 events."},
		},
		id:     func(v vals) string { return sv(v, "propertyId") },
		fromID: func(id string) vals { return vals{"propertyId": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r struct {
				BuiltIn     bool             `json:"builtIn"`
				Conversions []map[string]any `json:"conversions"`
			}
			pid := sv(v, "propertyId")
			if err := c.Do(ctx, http.MethodGet, "analytics/conversions", q("propertyId", pid), nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			if r.BuiltIn {
				return nil, nil
			}
			// the answer marks the primary and lists a null value field; the config says them only
			// when they are not the default (the first is primary, no value field)
			list := make([]any, 0, len(r.Conversions))
			for i, cv := range r.Conversions {
				e := map[string]any{"event": cv["event"]}
				if cv["valueAttr"] != nil {
					e["valueAttr"] = cv["valueAttr"]
				}
				if p, _ := cv["primary"].(bool); p && i != 0 {
					e["primary"] = true
				}
				list = append(list, e)
			}
			return vals{"propertyId": pid, "conversions": list}, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			return nil, c.Do(ctx, http.MethodPut, "analytics/conversions", nil, vals{"propertyId": sv(v, "propertyId"), "conversions": v["conversions"]}, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "analytics/conversions", q("propertyId", sv(v, "propertyId")), nil, nil)
		},
	}
}
