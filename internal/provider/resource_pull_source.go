package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// A pull source (IN-40): a scheduled fetch of a vendor API (a connector of the catalog that supports it) or of a bucket
// (s3, gcs, azure, r2). POST /sources/pulls creates it, PATCH changes the name, schedule, config,
// purposes, credential and enabled flag; the kind, connector, property and first-read time are fixed
// when it is created. The credential is sealed server-side and never read back.

// pullSourceRow keeps what the resource declares from a GET /sources/pulls/{id} answer.
func pullSourceRow(out vals) vals {
	return vals{"id": out["id"], "propertyId": out["propertyId"], "kind": out["kind"], "connector": out["connector"],
		"name": out["name"], "scheduleMinutes": out["scheduleMinutes"], "purposes": out["purposes"],
		"enabled": out["enabled"], "status": out["status"], "nextRunAt": out["nextRunAt"], "lastError": out["lastError"]}
}

func newPullSourceResource() resource.Resource {
	return &docResource{
		typ: "pull_source",
		desc: "A pull source: a scheduled, cursor-based read of a vendor API (a connector of the catalog that supports it) or of the files " +
			"under a prefix of a bucket (s3, gcs, azure, r2), queued as events like a webhook or an import. A run reads " +
			"at most 5,000 records or 60 seconds and continues from its cursor next time; an organisation runs one pull " +
			"at a time. The credential is read-only, sealed server-side and never read back. The kind, connector, " +
			"property and since cannot change; destroying the resource deletes the source and its run history, and " +
			"keeps the events it queued.",
		fields: []field{
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property the events land in."},
			{tf: "kind", api: "kind", required: true, replace: true, desc: "vendor_api or bucket."},
			{tf: "connector", api: "connector", replace: true, desc: "For vendor_api: a connector id of the catalog that supports pulling. Leave unset for a bucket."},
			{tf: "name", api: "name", required: true, desc: "Unique name in the organisation."},
			{tf: "schedule_minutes", api: "scheduleMinutes", kind: kNumber, required: true, desc: "Minutes between runs, 15-10080."},
			{tf: "since", api: "since", replace: true, writeOnly: true, desc: "RFC 3339 time: where the first vendor_api run starts reading (some vendors keep only a limited history)."},
			{tf: "secret", api: "secret", required: true, sensitive: true, writeOnly: true, desc: "The read-only credential: the read-only key or token the connector reads with (its integration page says which), or for a bucket a JSON document with the provider's read-only key."},
			{tf: "config", api: "config", kind: kJSON, writeOnly: true, desc: "Config as a JSON object (jsonencode): a store connector {shop}; a bucket {provider, bucket, prefix, format, mode, mapping, region|accountId|account}."},
			{tf: "purposes", api: "purposes", kind: kStrings, desc: "Purposes the events carry (analytics, personalization, ...)."},
			{tf: "enabled", api: "enabled", kind: kBool, def: true, desc: "false stops the schedule."},
			{tf: "status", api: "status", computed: true, desc: "pending, running, ok or error."},
			{tf: "next_run_at", api: "nextRunAt", computed: true, desc: "When the next run is queued."},
			{tf: "last_error", api: "lastError", computed: true, desc: "Why the last run failed, empty when it did not."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var out vals
			if err := c.Do(ctx, http.MethodGet, "sources/pulls/"+url.PathEscape(sv(v, "$id")), nil, nil, &out); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			return pullSourceRow(out), nil
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			var out vals
			if prior != nil {
				body := vals{}
				for _, k := range []string{"name", "scheduleMinutes", "secret", "config", "purposes", "enabled"} {
					if x, ok := v[k]; ok && x != nil && x != "" {
						body[k] = x
					}
				}
				body["enabled"] = v["enabled"] != false
				if err := c.Do(ctx, http.MethodPatch, "sources/pulls/"+url.PathEscape(sv(v, "$id")), nil, body, &out); err != nil {
					return nil, err
				}
				return pullSourceRow(out), nil
			}
			body := vals{"orgId": c.Org}
			for _, k := range []string{"propertyId", "kind", "connector", "name", "scheduleMinutes", "since", "secret", "config", "purposes"} {
				if x, ok := v[k]; ok && x != nil && x != "" {
					body[k] = x
				}
			}
			if err := c.Do(ctx, http.MethodPost, "sources/pulls", nil, body, &out); err != nil {
				return nil, err
			}
			if v["enabled"] == false {
				if err := c.Do(ctx, http.MethodPatch, "sources/pulls/"+url.PathEscape(sv(out, "id")), nil, vals{"enabled": false}, &out); err != nil {
					return nil, err
				}
			}
			return pullSourceRow(out), nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "sources/pulls/"+url.PathEscape(sv(v, "$id")), nil, nil, nil)
		},
	}
}
