package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newCampaignLinkResource() resource.Resource {
	return &docResource{
		typ:  "campaign_link",
		desc: "A campaign link (MK-57): a ref that names a declared touch type and an id. Any event whose page URL carries ?bv_ref=<ref>, from a browser or a server, records that touch. A ref names a campaign, a partner or a placement, never a person. The type, id and destination never change (a change recreates the link under another ref); destroy archives the link, and its ref is never reused.",
		fields: []field{
			{tf: "ref", api: "ref", required: true, replace: true, desc: "The ref, 6-64 characters of A-Z a-z 0-9 _ . ~ -."},
			{tf: "touch_type", api: "touchType", required: true, replace: true, desc: "A touch type declared with bivrotha_attribution_touch_type."},
			{tf: "touch_id", api: "touchId", required: true, replace: true, desc: "The partner, giveaway, creator or placement the link records; never a person."},
			{tf: "campaign", api: "campaign", desc: "Campaign name recorded on the touch."},
			{tf: "meta", api: "meta", kind: kJSON, desc: "Up to 20 string keys (use jsonencode); a report groups by one with groupBy=meta.<key>."},
			{tf: "property_id", api: "propertyId", replace: true, desc: "Limit the link to one property."},
			{tf: "destination_url", api: "destinationUrl", replace: true, desc: "http(s) URL the link lands on; `url` is it with bv_ref added."},
			{tf: "expires_at", api: "expiresAt", desc: "RFC 3339 time after which the link records no touch; the ref never expires without it."},
			{tf: "url", api: "url", computed: true, desc: "The destination with ?bv_ref added, when destination_url is set."},
		},
		id:     func(v vals) string { return sv(v, "ref") },
		fromID: func(id string) vals { return vals{"ref": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r vals
			if err := c.Do(ctx, http.MethodGet, "links/"+url.PathEscape(sv(v, "ref")), nil, nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			if r["archivedAt"] != nil {
				return nil, nil
			}
			return r, nil
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			var out vals
			if prior == nil {
				return out, c.Do(ctx, http.MethodPost, "links", nil, without(v, "url"), &out)
			}
			// the plan replaces the three fields as a whole: what the config leaves out is cleared
			body := vals{"campaign": "", "meta": map[string]any{}, "expiresAt": nil}
			for _, k := range []string{"campaign", "meta", "expiresAt"} {
				if v[k] != nil {
					body[k] = v[k]
				}
			}
			return out, c.Do(ctx, http.MethodPatch, "links/"+url.PathEscape(sv(v, "ref")), nil, body, &out)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "links/"+url.PathEscape(sv(v, "ref")), nil, nil, nil)
		},
		deleteNote: "The link is archived, not erased: it records no more touches and its ref is never reused.",
	}
}
