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
			{tf: "default_variant", api: "defaultVariant", required: true, desc: "Variant served outside the rollout."},
			{tf: "variants", api: "variants", kind: kJSON, def: "[]", desc: "JSON list of {key, weight} (use jsonencode)."},
			{tf: "audience", api: "audience", desc: "Audience id the flag targets (null = everyone)."},
			{tf: "rollout_pct", api: "rolloutPct", kind: kNumber, def: 100.0, desc: "Percent of the audience in the rollout."},
			{tf: "purpose", api: "purpose", def: "personalization",
				desc: "personalization (default) or necessary: an operational flag (kill switch, staged rollout) " +
					"served without personalization consent. A necessary flag cannot target by audience or prediction score."},
			{tf: "bucket_by", api: "bucketBy", def: "subject",
				desc: "What the bucket is hashed on: subject (default), first_seen_id (the variant survives signup) or group:<kind>."},
			{tf: "prerequisites", api: "prerequisites", kind: kJSON, def: "[]",
				desc: "JSON list of {flag, variant} (use jsonencode, at most 5): flags of the property that must serve " +
					"the variant to the same subject first, else this flag serves its default. No cycles."},
			{tf: "exclusion_group", api: "exclusionGroup",
				desc: "Exclusion group: flags of one group split the population so nobody is assigned by two of them. Needs exclusion_share."},
			{tf: "exclusion_share", api: "exclusionShare", kind: kNumber,
				desc: "Percent of the exclusion group this flag owns (above 0, at most 100). The server allocates the range " +
					"and keeps it until the share changes; a group with less free is refused."},
			{tf: "guardrails", api: "guardrails", kind: kJSON, def: "[]",
				desc: "JSON list of {event, max_drop_pct}: rollout guardrails compared before/after " +
					"the rollout; a breach kills the flag."},
			{tf: "rollout_plan", api: "rolloutPlan", kind: kJSON, def: "[]",
				desc: "JSON list of {pct, hold_secs} (use jsonencode): a staged rollout of at most 10 steps with a strictly rising pct. " +
					"An enabled flag serves the first step and moves to the next once the hold has passed and no guardrail is breached; the last step needs no hold."},
			{tf: "guardrail_baseline_days", api: "guardrailBaselineDays", kind: kNumber, def: 7.0,
				desc: "Days before the rollout used as the guardrail baseline (1 to 28)."},
		},
		id:     func(v vals) string { return sv(v, "propertyId") + "/" + sv(v, "key") },
		fromID: func(id string) vals { p := splitID(id, 2); return vals{"propertyId": p[0], "key": p[1]} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "flags", q("propertyId", sv(v, "propertyId")), "key", sv(v, "key"))
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{"key": v["key"], "enabled": v["enabled"], "defaultVariant": v["defaultVariant"],
				"variants": v["variants"], "audience": v["audience"], "rolloutPct": v["rolloutPct"],
				"purpose": v["purpose"], "bucketBy": v["bucketBy"],
				"prerequisites": v["prerequisites"], "exclusionGroup": v["exclusionGroup"], "exclusionShare": v["exclusionShare"],
				"guardrails": v["guardrails"], "guardrailBaselineDays": v["guardrailBaselineDays"],
				"rolloutPlan": v["rolloutPlan"]}
			if body["variants"] == nil {
				body["variants"] = []any{}
			}
			if body["purpose"] == nil {
				body["purpose"] = "personalization"
			}
			if body["bucketBy"] == nil {
				body["bucketBy"] = "subject"
			}
			if body["prerequisites"] == nil {
				body["prerequisites"] = []any{}
			}
			if body["guardrails"] == nil {
				body["guardrails"] = []any{}
			}
			if body["rolloutPlan"] == nil {
				body["rolloutPlan"] = []any{}
			}
			if body["guardrailBaselineDays"] == nil {
				body["guardrailBaselineDays"] = 7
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
