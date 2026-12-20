package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// alertChannelBody is the body of a channel: the filter is sent even when empty, so removing it
// from the configuration lets every alert through again.
func alertChannelBody(v vals, create bool) vals {
	filter := v["filter"]
	if filter == nil {
		filter = vals{}
	}
	body := vals{"target": v["target"], "filter": filter, "name": sv(v, "name")}
	if create {
		body["kind"] = v["kind"]
	} else {
		body["active"] = v["active"]
	}
	return body
}

func newAlertChannelResource() resource.Resource {
	return &docResource{
		typ: "alert_channel",
		desc: "An alert channel (OP-78): where alerts are sent, an email address or a webhook URL of any chat, " +
			"observability or paging tool (its payload shape is picked from the host), and which alerts it receives. " +
			"filter limits it by property, environment, alert kind and minimum severity; without it the channel gets every alert. " +
			"A filter that is too narrow silently drops alerts: test it with `bivrotha alerts channels test`. " +
			"The target of a webhook carries its token, so it is sensitive.",
		fields: []field{
			{tf: "kind", api: "kind", required: true, replace: true, desc: "email or webhook."},
			{tf: "target", api: "target", required: true, sensitive: true, desc: "An email address, or a public https webhook URL without credentials."},
			{tf: "name", api: "name", desc: "A label for the channel (up to 120 characters)."},
			{tf: "filter", api: "filter", kind: kJSON, desc: "JSON (use jsonencode) {propertyIds, environments, kinds, minSeverity}: which alerts the channel receives. An absent key matches everything."},
			{tf: "active", api: "active", kind: kBool, def: true, desc: "false keeps the channel but sends it nothing."},
			{tf: "signing_secret", api: "signingSecret", computed: true, sensitive: true, desc: "Webhook channels, when the operator enables signing: the secret the deliveries are signed with."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "observability/channels", nil, "id", sv(v, "$id"))
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			var out vals
			if prior == nil {
				err := c.Do(ctx, http.MethodPost, "observability/channels", nil, alertChannelBody(v, true), &out)
				return out, err
			}
			err := c.Do(ctx, http.MethodPatch, "observability/channels/"+sv(v, "$id"), nil, alertChannelBody(v, false), &out)
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			err := c.Do(ctx, http.MethodDelete, "observability/channels/"+sv(v, "$id"), nil, nil, nil)
			if isNotFound(err) {
				return nil
			}
			return err
		},
	}
}
