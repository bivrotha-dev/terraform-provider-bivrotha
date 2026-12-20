package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newAlertChannelResource() resource.Resource {
	return &docResource{
		typ:  "alert_channel",
		desc: "An alert channel (OP-85): where a monitor's alerts go, an email address or an https webhook. The target is write-only (a webhook URL carries its own token): it is kept from the configuration, never read back, and a change recreates the channel.",
		fields: []field{
			{tf: "kind", api: "kind", required: true, replace: true, desc: "`email` or `webhook`."},
			{tf: "target", api: "target", required: true, replace: true, sensitive: true, writeOnly: true, desc: "The email address, or the public https webhook URL."},
			{tf: "name", api: "name", desc: "Name the channel is listed by; unset = `<kind>:<8 hex of sha256(target)>`."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "observability/channels", nil, "id", sv(v, "$id"))
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			var out vals
			if prior == nil {
				body := vals{"orgId": c.Org, "kind": v["kind"], "target": v["target"]}
				if err := c.Do(ctx, http.MethodPost, "observability/channels", nil, body, &out); err != nil {
					return nil, err
				}
			} else {
				out = vals{"id": v["$id"]}
			}
			if n := sv(v, "name"); n != "" {
				err := c.Do(ctx, http.MethodPatch, "labels/alert-channels/"+url.PathEscape(sv(out, "id")), nil, vals{"name": n}, nil)
				return out, err
			}
			return out, nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "observability/channels", q("id", sv(v, "$id")), nil, nil)
		},
	}
}
