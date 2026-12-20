package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Audience destinations (AJ-29): one audience attached to a destination that takes membership, over
// /api/v1/destinations/{id}/bindings (an existing destination) or /api/v1/audiences/{id}/destinations
// (a new signed webhook). The id is "<destination id>/<binding id>". `enabled` is changed in place
// (PATCH); every other attribute change recreates the attachment. The API returns the config as digests
// only, so config, events and sync are kept from the configuration.

func bindingPath(v vals) string {
	return "destinations/" + url.PathEscape(sv(v, "destinationId")) + "/bindings"
}

// attachmentRow is the state of one attachment: the API's row with the keys the resource keeps.
func attachmentRow(out, v vals) vals {
	out["audienceId"] = firstNonEmpty(sv(out, "audienceId"), sv(v, "audienceId"), sv(out, "segmentId"))
	if st, ok := out["status"].(map[string]any); ok {
		out["state"] = st["state"]
	}
	return out
}

func firstNonEmpty(xs ...string) string {
	for _, x := range xs {
		if x != "" {
			return x
		}
	}
	return ""
}

func newAudienceDestinationResource() resource.Resource {
	return &docResource{
		typ: "audience_destination",
		desc: "An audience attached to a destination that takes membership: an existing destination " +
			"(`destination_id`, with the attachment's own settings in `config`: a list id, an audience id) or a " +
			"new signed webhook (`url`). A destination with at least one attachment receives audience events " +
			"only through its attachments. Destroy removes the attachment, not the destination (a webhook " +
			"destination created by `url` is removed with its last attachment). Set exactly one of " +
			"`destination_id` and `url`; the destination's catalog entry must be membership-capable " +
			"(`membership` in the catalog). `state` is the sync state (pending, syncing, in_sync, degraded, " +
			"disabled); `enabled = false` pauses the attachment.",
		fields: []field{
			{tf: "audience_id", api: "audienceId", required: true, replace: true, desc: "Id of the audience."},
			{tf: "destination_id", api: "destinationId", replace: true, desc: "Id of an existing destination that takes membership. Omit when `url` is set."},
			{tf: "url", api: "url", replace: true, desc: "An https endpoint: creates a signed webhook destination for the audience. Omit when `destination_id` is set."},
			{tf: "config", api: "config", kind: kJSON, writeOnly: true, replace: true, sensitive: true, desc: "JSON object (use jsonencode) with the driver's binding fields, e.g. {\"list_id\":\"123\"}."},
			{tf: "events", api: "events", kind: kStrings, writeOnly: true, replace: true, desc: "`audience_entered` and/or `audience_exited`; unset = both."},
			{tf: "sync", api: "sync", kind: kBool, def: true, writeOnly: true, replace: true, desc: "Send the audience's current members when the attachment is created."},
			{tf: "enabled", api: "enabled", kind: kBool, def: true, desc: "false pauses the attachment: nothing is queued through it and no sync runs."},
			{tf: "state", api: "state", computed: true, desc: "Sync state: pending, syncing, in_sync, degraded or disabled."},
			{tf: "secret", api: "secret", computed: true, sensitive: true, desc: "The signing secret of a webhook created by `url`; known only after create (never returned again)."},
		},
		id: func(v vals) string { return sv(v, "destinationId") + "/" + sv(v, "id") },
		fromID: func(id string) vals {
			d, b, _ := strings.Cut(id, "/")
			return vals{"destinationId": d, "id": b}
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var out vals
			if _, err := c.send(ctx, http.MethodGet, bindingPath(v)+"/"+url.PathEscape(sv(v, "id")), nil, nil, &out, ""); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			out["destinationId"] = v["destinationId"]
			return attachmentRow(out, v), nil
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			if prior != nil { // only `enabled` changes in place
				d, b, _ := strings.Cut(sv(prior, "$id"), "/")
				v["destinationId"], v["id"] = d, b
				var out vals
				body := vals{"enabled": v["enabled"] != false}
				if _, err := c.send(ctx, http.MethodPatch, bindingPath(v)+"/"+url.PathEscape(b), nil, body, &out, ""); err != nil {
					return nil, err
				}
				out["destinationId"] = d
				if s := sv(prior, "secret"); s != "" { // shown once at create: keep it
					out["secret"] = s
				}
				return attachmentRow(out, v), nil
			}
			hook, dest := sv(v, "url"), sv(v, "destinationId")
			if (hook == "") == (dest == "") {
				return nil, fmt.Errorf("set exactly one of destination_id and url")
			}
			var body vals
			var path string
			if hook != "" {
				events := []any{"audience_entered", "audience_exited"}
				if e, _ := v["events"].([]any); len(e) > 0 {
					events = e
				}
				path, body = "audiences/"+url.PathEscape(sv(v, "audienceId"))+"/destinations", vals{"type": "webhook", "url": hook, "events": events}
			} else {
				path, body = bindingPath(v), vals{"audienceId": v["audienceId"], "sync": v["sync"] != false}
				if m, _ := v["config"].(map[string]any); m != nil {
					body["config"] = m
				}
				if e, _ := v["events"].([]any); len(e) > 0 {
					body["events"] = e
				}
			}
			var out vals
			if _, err := c.send(ctx, http.MethodPost, path, nil, body, &out, ""); err != nil {
				return nil, err
			}
			if sv(out, "id") == "" {
				return nil, fmt.Errorf("attachment created but the API returned no id")
			}
			v["id"] = sv(out, "id")
			v["destinationId"] = firstNonEmpty(sv(out, "destinationId"), dest)
			out["destinationId"] = v["destinationId"]
			if v["enabled"] == false { // created live; pause it as asked
				if _, err := c.send(ctx, http.MethodPatch, bindingPath(v)+"/"+url.PathEscape(sv(v, "id")), nil, vals{"enabled": false}, nil, ""); err != nil {
					return nil, err
				}
				out["enabled"], out["state"] = false, "disabled"
			}
			return attachmentRow(out, v), nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			if sv(v, "url") != "" { // the audience route also removes the webhook destination it created
				_, err := c.send(ctx, http.MethodDelete, "audiences/"+url.PathEscape(sv(v, "audienceId"))+"/destinations/"+url.PathEscape(sv(v, "id")), nil, nil, nil, "")
				return err
			}
			_, err := c.send(ctx, http.MethodDelete, bindingPath(v)+"/"+url.PathEscape(sv(v, "id")), nil, nil, nil, "")
			return err
		},
	}
}
