package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// newEventPolicyResource: the per-property event policy (EV-3, EV-5, EV-13).
func newEventPolicyResource() resource.Resource {
	return &docResource{
		typ:  "event_policy",
		desc: "Event policy of one property: schema mode, PII mode, session timeout and per-event sampling and daily budgets (EV-3, EV-5, EV-13). The edge applies it within ~30s. Destroy restores the defaults (warn, flag, no rules).",
		fields: []field{
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property id."},
			{tf: "schema_mode", api: "schemaMode", def: "warn", desc: "off, warn, quarantine or reject."},
			{tf: "pii_mode", api: "piiMode", def: "flag", desc: "off, flag, redact or block."},
			{tf: "session_timeout_seconds", api: "sessionTimeoutSeconds", kind: kNumber, def: float64(1800), desc: "Inactivity in seconds that ends a session (60 to 86400, EV-22)."},
			{tf: "rules", api: "rules", kind: kJSON, desc: "Event name (or *) -> {sampleRate 0..1, dailyBudget}; use jsonencode."},
		},
		id:     func(v vals) string { return sv(v, "propertyId") },
		fromID: func(id string) vals { return vals{"propertyId": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r map[string]any
			pid := sv(v, "propertyId")
			if err := c.Do(ctx, http.MethodGet, "events/policy", q("propertyId", pid), nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			return vals{"propertyId": pid, "schemaMode": r["schemaMode"], "piiMode": r["piiMode"], "sessionTimeoutSeconds": r["sessionTimeoutSeconds"], "rules": r["rules"]}, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{"schemaMode": v["schemaMode"], "piiMode": v["piiMode"], "sessionTimeoutSeconds": v["sessionTimeoutSeconds"]}
			if v["rules"] != nil {
				body["rules"] = v["rules"]
			}
			return nil, c.Do(ctx, http.MethodPut, "events/policy", q("propertyId", sv(v, "propertyId")), body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodPut, "events/policy", q("propertyId", sv(v, "propertyId")), vals{}, nil)
		},
	}
}
