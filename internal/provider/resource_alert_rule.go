package provider

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// alertRuleQuery names the scope of a rule: the org's (no property_id) or one property's.
func alertRuleQuery(v vals) url.Values {
	if p := sv(v, "propertyId"); p != "" {
		return q("propertyId", p)
	}
	return nil
}

// alertRuleBody is the PUT body of one rule. Every optional field is sent, a null for one the
// configuration leaves out, so removing an argument resets it to the default.
func alertRuleBody(v vals) vals {
	return vals{"rules": []any{vals{
		"kind": v["kind"], "enabled": v["enabled"], "threshold": v["threshold"],
		"windowMinutes": v["windowMinutes"], "severity": v["severity"],
		"mutedUntil": v["mutedUntil"], "renotifyMinutes": v["renotifyMinutes"],
	}}}
}

// findAlertRule is the rule of this kind that is set at this scope, or nil when it only inherits.
func findAlertRule(ctx context.Context, c *Client, v vals) (vals, error) {
	var out struct {
		Rules []vals `json:"rules"`
	}
	if err := c.Do(ctx, http.MethodGet, "observability/rules", alertRuleQuery(v), nil, &out); err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	want := "org"
	if sv(v, "propertyId") != "" {
		want = "property"
	}
	for _, r := range out.Rules {
		if sv(r, "kind") != sv(v, "kind") || sv(r, "source") != want {
			continue
		}
		// the API writes milliseconds; the configuration writes plain RFC 3339
		if m := sv(r, "mutedUntil"); m != "" {
			if t, err := time.Parse(time.RFC3339Nano, m); err == nil {
				r["mutedUntil"] = t.UTC().Format(time.RFC3339)
			}
		}
		return r, nil
	}
	return nil, nil
}

func newAlertRuleResource() resource.Resource {
	return &docResource{
		typ: "alert_rule",
		desc: "An alert rule (OP-77): how one alert kind behaves for the org or for one property: on/off, threshold, " +
			"reading window, severity, mute and re-notify interval. Without property_id it is the org's rule, which " +
			"every property inherits unless it has its own. An argument left out uses the default of the kind " +
			"(GET /api/v1/observability/rules lists them). Privacy alerts (sensitive_detected, small_cohort_extraction, " +
			"key_exposure) can be muted but not disabled. Destroy removes the override.",
		fields: []field{
			{tf: "kind", api: "kind", required: true, replace: true, desc: "The alert kind, e.g. volume_zero or destination_failures."},
			{tf: "property_id", api: "propertyId", replace: true, desc: "The property the rule is for; without it the rule is the org's."},
			{tf: "enabled", api: "enabled", kind: kBool, def: true, desc: "false switches the kind off (not for privacy alerts)."},
			{tf: "threshold", api: "threshold", kind: kNumber, desc: "What the kind compares with (for volume_zero the events of a usual window below which a property is too small to judge). Only for kinds that have one."},
			{tf: "window_minutes", api: "windowMinutes", kind: kNumber, desc: "The reading window in minutes (5 to 1440); under 60 reads the 5-minute counters. Volume and quarantine kinds only."},
			{tf: "severity", api: "severity", desc: "info, warning or critical, in place of the kind's own."},
			{tf: "muted_until", api: "mutedUntil", desc: "RFC 3339 time in UTC (2026-12-20T00:00:00Z): no alert of the kind before it."},
			{tf: "renotify_minutes", api: "renotifyMinutes", kind: kNumber, desc: "Send a still-firing alert again every this many minutes (15 to 10080); without it the org's default, else once."},
		},
		id: func(v vals) string {
			p := sv(v, "propertyId")
			if p == "" {
				p = "org"
			}
			return p + "/" + sv(v, "kind")
		},
		fromID: func(id string) vals {
			p := splitID(id, 2)
			if p[0] == "org" {
				return vals{"kind": p[1]}
			}
			return vals{"propertyId": p[0], "kind": p[1]}
		},
		read: findAlertRule,
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			if err := c.Do(ctx, http.MethodPut, "observability/rules", alertRuleQuery(v), alertRuleBody(v), nil); err != nil {
				return nil, err
			}
			return findAlertRule(ctx, c, v)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			query := alertRuleQuery(v)
			if query == nil {
				query = url.Values{}
			}
			query.Set("kind", sv(v, "kind"))
			err := c.Do(ctx, http.MethodDelete, "observability/rules", query, nil, nil)
			if isNotFound(err) {
				return nil
			}
			return err
		},
	}
}
