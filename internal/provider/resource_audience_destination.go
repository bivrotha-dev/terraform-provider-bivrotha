package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Audience bindings: one audience sent to one existing destination, over
// /api/v1/destinations/{id}/bindings. The id is "<destination id>/<binding id>". A binding has no update
// route, so every attribute change recreates it. The API returns the config as digests only, so config,
// events and sync are kept from the configuration.

func bindingPath(v vals) string {
	return "destinations/" + url.PathEscape(sv(v, "destinationId")) + "/bindings"
}

func newAudienceDestinationResource() resource.Resource {
	return &docResource{
		typ: "audience_destination",
		desc: "An audience bound to an existing destination, with the binding's own settings (a list id, an " +
			"audience id). A destination with at least one binding receives audience events only through its " +
			"bindings. Destroy removes the binding, not the destination. Needs a destination whose catalog " +
			"entry has an audience-sync action (`audienceSync`).",
		fields: []field{
			{tf: "destination_id", api: "destinationId", required: true, replace: true, desc: "Id of the destination."},
			{tf: "audience_id", api: "audienceId", required: true, replace: true, desc: "Id of the audience."},
			{tf: "config", api: "config", kind: kJSON, writeOnly: true, replace: true, sensitive: true, desc: "JSON object (use jsonencode) with the driver's binding fields, e.g. {\"list_id\":\"123\"}."},
			{tf: "events", api: "events", kind: kStrings, writeOnly: true, replace: true, desc: "`audience_entered` and/or `audience_exited`; unset = both."},
			{tf: "sync", api: "sync", kind: kBool, def: true, writeOnly: true, replace: true, desc: "Send the audience's current members when the binding is created."},
		},
		id: func(v vals) string { return sv(v, "destinationId") + "/" + sv(v, "id") },
		fromID: func(id string) vals {
			d, b, _ := strings.Cut(id, "/")
			return vals{"destinationId": d, "id": b}
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var out []vals
			if _, err := c.send(ctx, http.MethodGet, bindingPath(v), nil, nil, &out, ""); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			for _, b := range out {
				if sv(b, "id") == sv(v, "id") {
					b["destinationId"] = v["destinationId"]
					b["audienceId"] = b["segmentId"]
					return b, nil
				}
			}
			return nil, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{"audienceId": v["audienceId"], "sync": v["sync"] != false}
			if m, _ := v["config"].(map[string]any); m != nil {
				body["config"] = m
			}
			if e, _ := v["events"].([]any); len(e) > 0 {
				body["events"] = e
			}
			var out vals
			if _, err := c.send(ctx, http.MethodPost, bindingPath(v), nil, body, &out, ""); err != nil {
				return nil, err
			}
			if sv(out, "id") == "" {
				return nil, fmt.Errorf("binding created but the API returned no id")
			}
			out["destinationId"] = v["destinationId"]
			out["audienceId"] = v["audienceId"]
			return out, nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			_, err := c.send(ctx, http.MethodDelete, bindingPath(v)+"/"+url.PathEscape(sv(v, "id")), nil, nil, nil, "")
			return err
		},
	}
}
