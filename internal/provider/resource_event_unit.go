package provider

import (
	"context"
	"net/http"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newEventUnitResource() resource.Resource {
	return &docResource{
		typ:  "event_unit",
		desc: "A unit that is not an ISO 4217 currency (EV-54): points, credits, tokens, stablecoins. A schema field of type units, {amount, unit}, is rounded half to even to the unit's decimals and reported on its own line, never converted. An ISO 4217 code is refused (409 unit_is_currency), the decimals of a unit that events carry cannot change (409 unit_in_use) and an org has at most 50 units.",
		fields: []field{
			{tf: "code", api: "code", required: true, replace: true, desc: "The unit's code, 2 to 12 upper case letters, digits or _, starting with a letter. Case does not matter."},
			{tf: "decimals", api: "decimals", kind: kNumber, required: true, desc: "Decimals amounts are rounded to, 0 to 18."},
			{tf: "kind", api: "kind", def: "other", desc: "crypto, points, credits or other."},
			{tf: "label", api: "label", def: "", desc: "A name for the dashboard and reports."},
		},
		id:     func(v vals) string { return strings.ToUpper(sv(v, "code")) },
		fromID: func(id string) vals { return vals{"code": strings.ToUpper(id)} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r struct {
				Items []map[string]any `json:"items"`
			}
			if err := c.Do(ctx, http.MethodGet, "events/units", nil, nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			for _, row := range r.Items {
				if strings.EqualFold(sv(row, "code"), sv(v, "code")) {
					return row, nil
				}
			}
			return nil, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			return nil, c.Do(ctx, http.MethodPut, "events/units", nil, without(v), nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "events/units/"+strings.ToUpper(sv(v, "code")), nil, nil, nil)
		},
	}
}
