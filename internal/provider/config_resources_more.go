package provider

import (
	"context"
	"net/http"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// The config-as-code kinds whose APIs other workstreams shipped (experiments, catalogs, warehouse
// connections, consent settings, SDK remote config), matching sdk/cli/src/apply/kinds.ts.

// without copies v minus the given keys and the internal "$id".
func without(v vals, keys ...string) vals {
	out := vals{}
	for k, x := range v {
		if k == "$id" || x == nil {
			continue
		}
		skip := false
		for _, s := range keys {
			skip = skip || k == s
		}
		if !skip {
			out[k] = x
		}
	}
	return out
}

func newExperimentResource() resource.Resource {
	return &docResource{
		typ:  "experiment",
		desc: "An experiment on a flag (FLG-2). Design fields change in place only while it is a draft; start and stop it with the API or dashboard.",
		fields: []field{
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property id."},
			{tf: "flag_key", api: "flagKey", required: true, replace: true, desc: "Key of the flag whose variants are compared."},
			{tf: "name", api: "name", required: true, desc: "Experiment name."},
			{tf: "primary_metric", api: "primaryMetric", required: true, desc: "Event name; conversion = did it after first exposure."},
			{tf: "hypothesis", api: "hypothesis", def: "", desc: "What you expect and why."},
			{tf: "guardrails", api: "guardrails", kind: kJSON, def: "[]", desc: "JSON list of {event, max_drop_pct} (use jsonencode)."},
			{tf: "control_variant", api: "controlVariant", desc: "Control variant (default: the flag's default_variant)."},
			{tf: "baseline_rate", api: "baselineRate", kind: kNumber, def: 0.1, desc: "Expected control conversion rate, 0-1."},
			{tf: "min_detectable_effect", api: "minDetectableEffect", kind: kNumber, def: 0.1, desc: "Relative lift to detect (0.1 = +10%)."},
			{tf: "alpha", api: "alpha", kind: kNumber, def: 0.05, desc: "Significance level."},
			{tf: "power", api: "power", kind: kNumber, def: 0.8, desc: "Statistical power."},
			{tf: "auto_rollback", api: "autoRollback", kind: kBool, def: true, desc: "Roll back when a guardrail drops."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "experiments", nil, "id", sv(v, "$id"))
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			var out vals
			if prior == nil {
				err := c.Do(ctx, http.MethodPost, "experiments", nil, without(v), &out)
				return out, err
			}
			err := c.Do(ctx, http.MethodPatch, "experiments/"+sv(prior, "$id"), nil, without(v, "propertyId", "flagKey"), &out)
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "experiments/"+sv(v, "$id"), nil, nil, nil)
		},
	}
}

func newCatalogResource() resource.Resource {
	put := func(ctx context.Context, c *Client, v vals) (vals, error) {
		return nil, c.Do(ctx, http.MethodPut, "catalogs", nil, vals{"name": v["name"], "description": sv(v, "description")}, nil)
	}
	return &docResource{
		typ:  "catalog",
		desc: "A named recommendation catalog (REC-4). Destroy deletes it with its items and feeds.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Catalog name (^[a-z0-9][a-z0-9_-]{0,63}$)."},
			{tf: "description", api: "description", def: "", desc: "What the catalog holds."},
		},
		id:     func(v vals) string { return sv(v, "name") },
		fromID: func(id string) vals { return vals{"name": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "catalogs", nil, "name", sv(v, "name"))
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) { return put(ctx, c, v) },
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "catalogs", q("name", sv(v, "name")), nil, nil)
		},
	}
}

func newWarehouseConnectionResource() resource.Resource {
	return &docResource{
		typ:  "warehouse_connection",
		desc: "A self-serve warehouse connection (WH-1). Secrets are sealed server-side and never read back; changing them rotates them in place. Other changes replace the connection (refused while a model or export uses it).",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Connection name."},
			{tf: "driver", api: "driver", required: true, replace: true, desc: "postgres, mysql, bigquery, snowflake, databricks, s3, gcs or azure."},
			{tf: "config", api: "config", kind: kJSON, def: "{}", replace: true, desc: "Non-secret settings as a JSON object of strings (bucket, region, project...)."},
			{tf: "secrets", api: "secrets", kind: kJSON, required: true, sensitive: true, writeOnly: true, desc: "Secret values as a JSON object of strings (dsn, password, key...)."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "warehouse/connections", nil, "id", sv(v, "$id"))
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			if prior != nil { // only secrets change in place (the rest forces replacement)
				return vals{"id": sv(prior, "$id")}, c.Do(ctx, http.MethodPut, "warehouse/connections/"+sv(prior, "$id"), nil, vals{"secrets": v["secrets"]}, nil)
			}
			var out vals
			err := c.Do(ctx, http.MethodPost, "warehouse/connections", nil, without(v), &out)
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "warehouse/connections/"+sv(v, "$id"), nil, nil, nil)
		},
	}
}

// consentRegions keeps one property's rows in the API's input shape, sorted by region, so state compares stably.
func consentRegions(rows []any, propertyID string) []any {
	out := []any{}
	for _, r := range rows {
		m, ok := r.(map[string]any)
		if !ok || sv(m, "propertyId") != propertyID {
			continue
		}
		out = append(out, map[string]any{
			"region": strings.ToUpper(sv(m, "region")), "mode": m["mode"], "defaultPurposes": m["defaultPurposes"],
			"honorGpc": m["honorGpc"], "honorDnt": m["honorDnt"], "verifyConsentRef": m["verifyConsentRef"],
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return sv(out[i].(map[string]any), "region") < sv(out[j].(map[string]any), "region")
	})
	return out
}

func newConsentSettingsResource() resource.Resource {
	put := func(ctx context.Context, c *Client, pid string, regions any) error {
		return c.Do(ctx, http.MethodPut, "consent/settings", nil, vals{"orgId": c.Org, "propertyId": pid, "regions": regions}, nil)
	}
	return &docResource{
		typ:  "consent_settings",
		desc: "Consent jurisdiction defaults of one property (CON-2, CON-12): the whole region set. Destroy clears the property's overrides so the org-wide rows apply. Sensitive under an approval policy: prefer `bivrotha apply`, or set the provider's approval_id.",
		fields: []field{
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property id."},
			{tf: "regions", api: "regions", kind: kJSON, required: true, desc: "JSON list of {region, mode (opt_in|opt_out), defaultPurposes, honorGpc, honorDnt, verifyConsentRef}; give every field so it reads back equal."},
		},
		id:     func(v vals) string { return sv(v, "propertyId") },
		fromID: func(id string) vals { return vals{"propertyId": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r struct {
				Regions []any `json:"regions"`
			}
			pid := sv(v, "propertyId")
			if err := c.Do(ctx, http.MethodGet, "consent/settings", q("propertyId", pid), nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			regions := consentRegions(r.Regions, pid)
			if len(regions) == 0 {
				return nil, nil
			}
			return vals{"propertyId": pid, "regions": regions}, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			return nil, put(ctx, c, sv(v, "propertyId"), v["regions"])
		},
		del: func(ctx context.Context, c *Client, v vals) error { return put(ctx, c, sv(v, "propertyId"), []any{}) },
	}
}

func newSdkConfigResource() resource.Resource {
	return &docResource{
		typ:  "sdk_config",
		desc: "The SDK remote config document of one property (WEB-14). Prod properties need provider confirm_environment = \"prod\". Destroy saves an empty document (SDK defaults).",
		fields: []field{
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property id."},
			{tf: "config", api: "config", kind: kJSON, required: true, desc: "The document as JSON (enabled, sampling, allowEvents, autocapture, ...; use jsonencode)."},
		},
		id:     func(v vals) string { return sv(v, "propertyId") },
		fromID: func(id string) vals { return vals{"propertyId": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r struct {
				Config    map[string]any `json:"config"`
				UpdatedAt *string        `json:"updatedAt"`
			}
			pid := sv(v, "propertyId")
			if err := c.Do(ctx, http.MethodGet, "sdk-config", q("propertyId", pid), nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			if r.UpdatedAt == nil {
				return nil, nil
			}
			return vals{"propertyId": pid, "config": r.Config}, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			return nil, c.Do(ctx, http.MethodPut, "sdk-config", q("propertyId", sv(v, "propertyId")), v["config"], nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodPut, "sdk-config", q("propertyId", sv(v, "propertyId")), vals{}, nil)
		},
	}
}

// newEventPolicyResource: the per-property event policy (EV-3, EV-5, EV-13).
func newEventPolicyResource() resource.Resource {
	return &docResource{
		typ:  "event_policy",
		desc: "Event policy of one property: schema mode, PII mode and per-event sampling and daily budgets (EV-3, EV-5, EV-13). The edge applies it within ~30s. Destroy restores the defaults (warn, flag, no rules).",
		fields: []field{
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property id."},
			{tf: "schema_mode", api: "schemaMode", def: "warn", desc: "off, warn, quarantine or reject."},
			{tf: "pii_mode", api: "piiMode", def: "flag", desc: "off, flag, redact or block."},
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
			return vals{"propertyId": pid, "schemaMode": r["schemaMode"], "piiMode": r["piiMode"], "rules": r["rules"]}, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{"schemaMode": v["schemaMode"], "piiMode": v["piiMode"]}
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

// newSchemaSettingsResource: per event name, allowed schema changes and sensitive fields (EV-4,
// EV-5).
func newSchemaSettingsResource() resource.Resource {
	return &docResource{
		typ:  "schema_settings",
		desc: "Schema settings of one event name: which schema changes are allowed (none, " +
			"minor, major) and which top-level attributes are sensitive, with the purposes allowed " +
			"to keep each (EV-4, EV-5). Destroy restores the defaults (major, nothing sensitive).",
		fields: []field{
			{tf: "event_name", api: "eventName", required: true, replace: true, desc: "Event name."},
			{tf: "compatibility", api: "compatibility", def: "major", desc: "none, minor or major."},
			{tf: "sensitive", api: "sensitive", kind: kJSON, desc: "Attribute -> purposes allowed " +
				"to keep it (an empty list drops it for every purpose); use jsonencode."},
		},
		id:     func(v vals) string { return sv(v, "eventName") },
		fromID: func(id string) vals { return vals{"eventName": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var rows []map[string]any
			name := sv(v, "eventName")
			err := c.Do(ctx, http.MethodGet, "schemas/settings", q("event", name), nil, &rows)
			if err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			return schemaSettingsRow(rows, name), nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{"eventName": sv(v, "eventName"), "compatibility": v["compatibility"]}
			if v["sensitive"] != nil {
				body["sensitive"] = v["sensitive"]
			}
			return nil, c.Do(ctx, http.MethodPut, "schemas/settings", nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			body := vals{"eventName": sv(v, "eventName"), "compatibility": "major", "sensitive": vals{}}
			return c.Do(ctx, http.MethodPut, "schemas/settings", nil, body, nil)
		},
	}
}

// schemaSettingsRow picks the event's row from GET /schemas/settings (nil: never saved).
func schemaSettingsRow(rows []map[string]any, name string) vals {
	for _, r := range rows {
		if r["eventName"] == name {
			return vals{
				"eventName":     name,
				"compatibility": r["compatibility"],
				"sensitive":     r["sensitive"],
			}
		}
	}
	return nil
}
