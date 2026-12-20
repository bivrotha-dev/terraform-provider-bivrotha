package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// A log drain (OP-84): ships one stream of the organisation's records (requests, deliveries, alerts or
// audit) to an HTTPS intake or an S3-compatible bucket. Name, config, secrets and enabled change in
// place (PATCH); the kind and the stream recreate it.
func newLogDrainResource() resource.Resource {
	return &docResource{
		typ: "log_drain",
		desc: "A log drain: ships the requests, deliveries, alerts or audit stream to an HTTPS intake (NDJSON " +
			"batches signed with X-Bivrotha-Signature) or an S3-compatible bucket (gzip NDJSON objects). Secrets " +
			"are sealed server-side and never read back. A drain that fails 50 batches in a row is switched off " +
			"and raises the alert drain_disabled; setting enabled to true again switches it back on. With stream = \"audit\" " +
			"the drain is the continuous audit stream: every audit entry in order, at least once, with the hash " +
			"chain proof (an audit stream is retried for 24 hours before it is switched off; creating one needs " +
			"audit.read and org.manage). Replay it from a seq with POST /log-drains/{id}/replay.",
		fields: []field{
			{tf: "name", api: "name", required: true, desc: "Drain name, unique in the organisation."},
			{tf: "kind", api: "kind", required: true, replace: true, desc: "https or object_storage."},
			{tf: "stream", api: "stream", required: true, replace: true, desc: "requests, deliveries, alerts or audit."},
			{tf: "config", api: "config", kind: kJSON, required: true, desc: "Non-secret settings as a JSON object. https: {\"url\": \"https://…\", \"authHeader\": \"Authorization\"}. object_storage: {\"endpoint\": \"https://…\", \"bucket\": \"…\", \"region\": \"…\", \"prefix\": \"…\"}."},
			{tf: "secrets", api: "secrets", kind: kJSON, sensitive: true, writeOnly: true, desc: "Secret values as a JSON object of strings. https: {\"token\": \"…\"}. object_storage: {\"accessKeyId\": \"…\", \"secretAccessKey\": \"…\"}."},
			{tf: "enabled", api: "enabled", kind: kBool, def: true, desc: "False pauses the drain; true switches a drain that was switched off back on."},
			{tf: "signing_secret", api: "signingSecret", computed: true, sensitive: true, desc: "https drains: the secret to verify X-Bivrotha-Signature with."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "log-drains", nil, "id", sv(v, "$id"))
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			var out vals
			if prior != nil {
				body := vals{"name": v["name"], "config": v["config"], "enabled": v["enabled"]}
				if s, ok := v["secrets"]; ok && s != nil {
					body["secrets"] = s
				}
				err := c.Do(ctx, http.MethodPatch, "log-drains/"+sv(prior, "$id"), nil, body, &out)
				return out, err
			}
			err := c.Do(ctx, http.MethodPost, "log-drains", nil, without(v), &out)
			if err != nil {
				return nil, err
			}
			// a drain is created on; a paused one is switched off right after
			if v["enabled"] == false {
				err = c.Do(ctx, http.MethodPatch, "log-drains/"+sv(out, "id"), nil, vals{"enabled": false}, &out)
			}
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "log-drains/"+sv(v, "$id"), nil, nil, nil)
		},
	}
}
