package provider

import (
	"context"
	"net/http"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newAttributionCodeResource() resource.Resource {
	return &docResource{
		typ:  "attribution_code",
		desc: "A coupon or promotion code that is a touch of its own (MK-59): an event that carries the code in coupon or coupons (any case) records the touch of its type and id at its own time, with no click. A code names exactly one touch. Destroy removes the code; touches already recorded stay until they expire.",
		fields: []field{
			{tf: "code", api: "code", required: true, replace: true, desc: "The code; stored trimmed and lower-cased, so STREAM10 and stream10 are one."},
			{tf: "touch_type", api: "touchType", required: true, desc: "A touch type declared with bivrotha_attribution_touch_type."},
			{tf: "touch_id", api: "touchId", required: true, desc: "The creator, partner or campaign the code credits."},
			{tf: "campaign", api: "campaign", desc: "Campaign name recorded on the touch."},
			{tf: "expires_at", api: "expiresAt", desc: "RFC 3339 time after which the code records no touch."},
		},
		id:     func(v vals) string { return strings.ToLower(strings.TrimSpace(sv(v, "code"))) },
		fromID: func(id string) vals { return vals{"code": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r vals
			err := c.Do(ctx, http.MethodGet, "analytics/attribution/codes", q("code", sv(v, "code")), nil, &r)
			if err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			if r["code"] == nil {
				return nil, nil
			}
			return r, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			return nil, c.Do(ctx, http.MethodPut, "analytics/attribution/codes", nil, v, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "analytics/attribution/codes", q("code", sv(v, "code")), nil, nil)
		},
	}
}
