package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newWebhookResource() resource.Resource {
	return &docResource{
		typ:  "webhook",
		desc: "A management-event webhook (API-9): an https endpoint subscribed to events such as config.*. The signing secret is returned once, on create, and kept in state (sensitive); rotate it by recreating the webhook. Config lock (DX-68) applies to a webhook of the file's.",
		fields: []field{
			{tf: "url", api: "url", required: true, replace: true, desc: "The https endpoint. Changing it recreates the webhook."},
			{tf: "events", api: "events", kind: kStrings, required: true, desc: "Event patterns to deliver, e.g. `config.*` or `*`."},
			{tf: "description", api: "description", desc: "Free text."},
			{tf: "enabled", api: "enabled", kind: kBool, def: true, desc: "Delivery on or off."},
			{tf: "secret", api: "secret", computed: true, sensitive: true, desc: "Signing secret, shown once at create."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "webhooks", nil, "id", sv(v, "$id"))
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			var out vals
			if prior == nil {
				body := vals{"orgId": c.Org, "url": v["url"], "events": v["events"]}
				if d := sv(v, "description"); d != "" {
					body["description"] = d
				}
				if err := c.Do(ctx, http.MethodPost, "webhooks", nil, body, &out); err != nil {
					return nil, err
				}
				if e, _ := v["enabled"].(bool); !e && v["enabled"] != nil { // create takes no enabled
					err := c.Do(ctx, http.MethodPatch, "webhooks/"+url.PathEscape(sv(out, "id")), nil, vals{"enabled": false}, nil)
					return out, err
				}
				return out, nil
			}
			err := c.Do(ctx, http.MethodPatch, "webhooks/"+url.PathEscape(sv(v, "$id")), nil,
				without(v, "url", "secret", "$id"), &out)
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "webhooks/"+url.PathEscape(sv(v, "$id")), nil, nil, nil)
		},
	}
}
