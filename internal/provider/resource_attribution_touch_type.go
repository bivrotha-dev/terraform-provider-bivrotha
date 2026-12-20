package provider

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newAttributionTouchTypeResource() resource.Resource {
	return &docResource{
		typ:  "attribution_touch_type",
		desc: "A touch type attribution credits besides UTM, click-id and referrer touches (MK-53): a partner, a referral or affiliate code, a creator link. The id of a touch is read from a URL parameter, an event attribute or a named event; a `touch` event feeds any type. Destroy removes the type; its stored touches stay until they expire.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Type name (^[a-z][a-z0-9_]{0,31}$); not marketing or exposure."},
			{tf: "url_param", api: "urlParam", desc: "A query parameter of the page URL that names the id, such as p."},
			{tf: "attribute", api: "attribute", desc: "An event attribute (dotted path) that names the id, such as promo.code."},
			{tf: "event_name", api: "eventName", desc: "An event whose every occurrence is a touch of this type; the id is read from id_attr."},
			{tf: "id_attr", api: "idAttr", def: "id", desc: "Where event_name events carry the id."},
			{tf: "campaign_attr", api: "campaignAttr", def: "campaign", desc: "Where the campaign of a touch is read from."},
			{tf: "lookback_days", api: "lookbackDays", kind: kNumber, def: float64(30), desc: "Days a touch can still be credited with a conversion, 1-365."},
			{tf: "weight", api: "weight", kind: kNumber, def: float64(1), desc: "The share of a model's credit a touch can take, above 0 up to 1."},
			{tf: "exposure", api: "exposure", kind: kBool, def: false, desc: "A view with no click (MK-60): fed by event_name only, credited only when a report asks for exposure. Set lookback_days (at most 30), weight and profile_trait explicitly: the 1-day, 0.25 and false defaults of an exposure apply only when the API is called without them."},
			{tf: "profile_trait", api: "profileTrait", kind: kBool, def: true, desc: "Keep the first touch of the type on the profile as acquired.<name>.id, .campaign and .at."},
		},
		id:     func(v vals) string { return sv(v, "name") },
		fromID: func(id string) vals { return vals{"name": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r struct {
				TouchTypes []map[string]any `json:"touchTypes"`
			}
			if err := c.Do(ctx, http.MethodGet, "analytics/attribution/touch-types", nil, nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			for _, t := range r.TouchTypes {
				if fmt.Sprint(t["name"]) == sv(v, "name") {
					return t, nil
				}
			}
			return nil, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			return nil, c.Do(ctx, http.MethodPut, "analytics/attribution/touch-types", nil, without(v), nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "analytics/attribution/touch-types", q("name", sv(v, "name")), nil, nil)
		},
	}
}
