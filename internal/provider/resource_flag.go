package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newFlagResource() resource.Resource {
	return &docResource{
		typ:  "flag",
		desc: "A feature flag or experiment of a property (variants with weights, audience targeting, rollout). Writes to a prod property need provider confirm_environment = \"prod\".",
		fields: []field{
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property id."},
			{tf: "key", api: "key", required: true, replace: true, desc: "Flag key (^[a-z][a-z0-9_.-]{0,63}$)."},
			{tf: "enabled", api: "enabled", kind: kBool, required: true, desc: "On or off."},
			{tf: "default_variant", api: "default_variant", required: true, desc: "Variant served outside the rollout."},
			{tf: "variants", api: "variants", kind: kJSON, def: "[]", desc: "JSON list of {key, weight} (use jsonencode)."},
			{tf: "audience", api: "audience", desc: "Audience id the flag targets (null = everyone)."},
			{tf: "rollout_pct", api: "rollout_pct", kind: kNumber, def: 100.0, desc: "Percent of the audience in the rollout."},
			{tf: "purpose", api: "purpose", def: "personalization",
				desc: "personalization (default) or necessary: an operational flag (kill switch, staged rollout) " +
					"served without personalization consent. A necessary flag cannot target by audience or prediction score."},
			{tf: "bucket_by", api: "bucket_by", def: "subject",
				desc: "What the bucket is hashed on: subject (default), first_seen_id (the variant survives signup) or group:<kind>."},
			{tf: "guardrails", api: "guardrails", kind: kJSON, def: "[]",
				desc: "JSON list of {event, max_drop_pct}: rollout guardrails compared before/after " +
					"the rollout; a breach kills the flag."},
			{tf: "guardrail_baseline_days", api: "guardrail_baseline_days", kind: kNumber, def: 7.0,
				desc: "Days before the rollout used as the guardrail baseline (1 to 28)."},
		},
		id:     func(v vals) string { return sv(v, "propertyId") + "/" + sv(v, "key") },
		fromID: func(id string) vals { p := splitID(id, 2); return vals{"propertyId": p[0], "key": p[1]} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "flags", q("propertyId", sv(v, "propertyId")), "key", sv(v, "key"))
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{"key": v["key"], "enabled": v["enabled"], "default_variant": v["default_variant"],
				"variants": v["variants"], "audience": v["audience"], "rollout_pct": v["rollout_pct"],
				"purpose": v["purpose"], "bucket_by": v["bucket_by"],
				"guardrails": v["guardrails"], "guardrail_baseline_days": v["guardrail_baseline_days"]}
			if body["variants"] == nil {
				body["variants"] = []any{}
			}
			if body["purpose"] == nil {
				body["purpose"] = "personalization"
			}
			if body["bucket_by"] == nil {
				body["bucket_by"] = "subject"
			}
			if body["guardrails"] == nil {
				body["guardrails"] = []any{}
			}
			if body["guardrail_baseline_days"] == nil {
				body["guardrail_baseline_days"] = 7
			}
			var out vals
			err := c.Do(ctx, http.MethodPut, "flags/"+url.PathEscape(sv(v, "key")), q("propertyId", sv(v, "propertyId")), body, &out)
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "flags/"+url.PathEscape(sv(v, "key")), q("propertyId", sv(v, "propertyId")), nil, nil)
		},
	}
}
