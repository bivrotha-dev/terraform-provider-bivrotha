package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Config-as-code kinds beyond the original six, with the same coverage as `bivrotha apply` (sdk/cli/src/apply/kinds.ts).

func q(kv ...string) url.Values {
	v := url.Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		v.Set(kv[i], kv[i+1])
	}
	return v
}

func sv(v vals, k string) string {
	if x, ok := v[k]; ok && x != nil {
		return fmt.Sprint(x)
	}
	return ""
}

// findIn lists path and returns the row whose key field equals val.
func (c *Client) findIn(ctx context.Context, path string, query url.Values, key, val string) (vals, error) {
	var raw any
	if err := c.Do(ctx, http.MethodGet, path, query, nil, &raw); err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	rows, _ := raw.([]any)
	if m, ok := raw.(map[string]any); ok {
		rows, _ = m["items"].([]any)
	}
	for _, r := range rows {
		if m, ok := r.(map[string]any); ok && fmt.Sprint(m[key]) == val {
			return m, nil
		}
	}
	return nil, nil
}

func splitID(id string, n int) []string {
	p := strings.SplitN(id, "/", n)
	for len(p) < n {
		p = append(p, "")
	}
	return p
}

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
				"guardrails": v["guardrails"], "guardrail_baseline_days": v["guardrail_baseline_days"]}
			if body["variants"] == nil {
				body["variants"] = []any{}
			}
			if body["guardrails"] == nil {
				body["guardrails"] = []any{}
			}
			if body["guardrail_baseline_days"] == nil {
				body["guardrail_baseline_days"] = 7
			}
			var out vals
			err := c.Do(ctx, http.MethodPut, "flags", q("propertyId", sv(v, "propertyId")), body, &out)
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "flags", q("propertyId", sv(v, "propertyId"), "key", sv(v, "key")), nil, nil)
		},
	}
}

func newPredictionResource() resource.Resource {
	return &docResource{
		typ:  "prediction",
		desc: "A prediction model spec. An edit clears the trained weights so the next run retrains. Destroy retires it.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Model name."},
			{tf: "features", api: "features", kind: kStrings, required: true, desc: "Feature names."},
			{tf: "purpose", api: "purpose", required: true, desc: "PURPOSE_* the model serves."},
			{tf: "l2", api: "l2", kind: kNumber, def: 0.01, desc: "L2 regularisation."},
			{tf: "learning_rate", api: "learning_rate", kind: kNumber, def: 0.5, desc: "Learning rate."},
			{tf: "epochs", api: "epochs", kind: kNumber, def: 200.0, desc: "Training epochs."},
			{tf: "holdout_pct", api: "holdout_pct", kind: kNumber, def: 20.0, desc: "Holdout percent."},
			{tf: "min_examples", api: "min_examples", kind: kNumber, def: 100.0, desc: "Minimum training examples."},
		},
		id:     func(v vals) string { return sv(v, "name") },
		fromID: func(id string) vals { return vals{"name": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			row, err := c.findIn(ctx, "predictions", nil, "name", sv(v, "name"))
			if row == nil || err != nil {
				return nil, err
			}
			spec, _ := row["spec"].(map[string]any)
			out := vals{"name": row["name"]}
			for k, x := range spec {
				out[k] = x
			}
			return out, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			spec := vals{}
			for k, x := range v {
				if k != "$id" {
					spec[k] = x
				}
			}
			return nil, c.Do(ctx, http.MethodPost, "predictions", nil, vals{"orgId": c.Org, "spec": spec}, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "predictions", q("name", sv(v, "name")), nil, nil)
		},
	}
}

func newJourneyResource() resource.Resource {
	publish := func(ctx context.Context, c *Client, id string, v, prior vals) error {
		if d := v["definition"]; d != nil && !jsonEqual(d, prior["definition"]) {
			if err := c.Do(ctx, http.MethodPost, "journeys/"+id, nil, vals{"orgId": c.Org, "definition": d}, nil); err != nil {
				return err
			}
		}
		if st := v["status"]; st != nil && st != prior["status"] {
			return c.Do(ctx, http.MethodPost, "journeys/"+id, nil, vals{"orgId": c.Org, "status": st}, nil)
		}
		return nil
	}
	return &docResource{
		typ:        "journey",
		desc:       "A journey. A changed definition publishes the next immutable version. Destroy pauses it (journeys keep their history).",
		deleteNote: "Journeys cannot be deleted; it was paused.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Journey name."},
			{tf: "status", api: "status", desc: "draft, live or paused."},
			{tf: "definition", api: "definition", kind: kJSON, desc: "Journey definition (use jsonencode)."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "journeys", nil, "id", sv(v, "$id"))
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			id := sv(v, "$id")
			if prior == nil {
				var r vals
				if err := c.Do(ctx, http.MethodPost, "journeys", nil, vals{"orgId": c.Org, "name": v["name"]}, &r); err != nil {
					return nil, err
				}
				id, prior = sv(r, "id"), vals{}
			}
			return vals{"id": id}, publish(ctx, c, id, v, prior)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodPost, "journeys/"+sv(v, "$id"), nil, vals{"orgId": c.Org, "status": "paused"}, nil)
		},
	}
}

func newIdentityRulesResource() resource.Resource {
	return &docResource{
		typ:        "identity_rules",
		desc:       "The org's identity resolution rules (one per org). Each change saves a new version for future observations.",
		deleteNote: "Identity rules cannot be deleted; the last version stays active.",
		fields: []field{
			{tf: "priority", api: "priority", kind: kStrings, required: true, desc: "Methods in priority order: network_handoff, contact_token, account_id, property_id."},
			{tf: "limits", api: "limits", kind: kJSON, def: "{}", desc: "Per-method link limits as a JSON object."},
		},
		id: func(vals) string { return "identity_rules" },
		read: func(ctx context.Context, c *Client, _ vals) (vals, error) {
			var r struct {
				Rules vals `json:"rules"`
			}
			if err := c.Do(ctx, http.MethodGet, "identity/rules", nil, nil, &r); err != nil {
				return nil, err
			}
			return r.Rules, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			limits := v["limits"]
			if limits == nil {
				limits = vals{}
			}
			return nil, c.Do(ctx, http.MethodPost, "identity/rules", nil, vals{"priority": v["priority"], "limits": limits}, nil)
		},
	}
}

func newHandoffResource() resource.Resource {
	put := func(ctx context.Context, c *Client, pid string, on bool) error {
		return c.Do(ctx, http.MethodPut, "handoff", nil, vals{"orgId": c.Org, "propertyId": pid, "enabled": on}, nil)
	}
	return &docResource{
		typ:  "handoff",
		desc: "Network-ID handoff for a property (the network sharing switch). Destroy turns it off.",
		fields: []field{
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property id."},
			{tf: "enabled", api: "enabled", kind: kBool, required: true, desc: "Handoff on or off."},
		},
		id:     func(v vals) string { return sv(v, "propertyId") },
		fromID: func(id string) vals { return vals{"propertyId": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "handoff", nil, "propertyId", sv(v, "propertyId"))
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			on, _ := v["enabled"].(bool)
			return nil, put(ctx, c, sv(v, "propertyId"), on)
		},
		del: func(ctx context.Context, c *Client, v vals) error { return put(ctx, c, sv(v, "propertyId"), false) },
	}
}

func newWarehouseModelResource() resource.Resource {
	return &docResource{
		typ:  "warehouse_model",
		desc: "A warehouse sync model (rows of a query become events). Any change replaces the model.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Model name."},
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property the events land in."},
			{tf: "driver", api: "driver", required: true, replace: true, desc: "postgres, mysql, bigquery, snowflake or databricks."},
			{tf: "connection_id", api: "connectionId", replace: true, desc: "Self-serve warehouse connection (sealed credentials) to pull from."},
			{tf: "dsn_env", api: "dsnEnv", replace: true, desc: "Deprecated, operator-only: name of a BV_WH_* env var; refused unless the operator enables it. Use connection_id."},
			{tf: "query", api: "query", required: true, replace: true, desc: "SQL query."},
			{tf: "primary_key", api: "primaryKey", kind: kStrings, required: true, replace: true, desc: "Primary key columns."},
			{tf: "watermark_column", api: "watermarkColumn", replace: true, desc: "Incremental sync column."},
			{tf: "interval_seconds", api: "intervalSeconds", kind: kNumber, def: 3600.0, desc: "Sync interval."},
			{tf: "mapping", api: "mapping", kind: kJSON, required: true, replace: true, desc: "Column mapping (subjectColumn, purposes...) as JSON."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "warehouse/models", nil, "id", sv(v, "$id"))
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			if prior != nil { // only interval_seconds updates in place, and the API has no update: replace
				if err := c.Do(ctx, http.MethodDelete, "warehouse/models", q("id", sv(prior, "$id")), nil, nil); err != nil && !isNotFound(err) {
					return nil, err
				}
			}
			body := vals{}
			for k, x := range v {
				if k != "$id" {
					body[k] = x
				}
			}
			var out vals
			err := c.Do(ctx, http.MethodPost, "warehouse/models", nil, body, &out)
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "warehouse/models", q("id", sv(v, "$id")), nil, nil)
		},
	}
}

func newMemberResource() resource.Resource {
	return &docResource{
		typ:        "member",
		desc:       "A member's role grant (org-wide or for one property). The user must have signed up.",
		deleteNote: "The management API has no member removal route yet; the grant was left in place. Remove it in the dashboard.",
		fields: []field{
			{tf: "email", api: "email", required: true, replace: true, desc: "User email."},
			{tf: "role", api: "role", required: true, desc: "owner, admin, analyst, developer, approver or viewer."},
			{tf: "property_id", api: "propertyId", replace: true, desc: "Limit the grant to one property."},
			{tf: "environment", api: "environment", desc: "Limit the grant to dev, staging or prod properties."},
		},
		id: func(v vals) string {
			p := sv(v, "propertyId")
			if p == "" {
				p = "*"
			}
			return sv(v, "email") + "/" + p
		},
		fromID: func(id string) vals {
			p := splitID(id, 2)
			if p[1] == "*" {
				return vals{"email": p[0]}
			}
			return vals{"email": p[0], "propertyId": p[1]}
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var rows []vals
			if err := c.Do(ctx, http.MethodGet, "users", nil, nil, &rows); err != nil {
				return nil, err
			}
			for _, r := range rows {
				if sv(r, "email") == sv(v, "email") && sv(r, "propertyId") == sv(v, "propertyId") {
					return r, nil
				}
			}
			return nil, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{"orgId": c.Org, "email": v["email"], "role": v["role"]}
			for _, k := range []string{"propertyId", "environment"} {
				if v[k] != nil {
					body[k] = v[k]
				}
			}
			return nil, c.Do(ctx, http.MethodPost, "users", nil, body, nil)
		},
	}
}

func newConnectorSourceResource() resource.Resource {
	return &docResource{
		typ:  "connector_source",
		desc: "An inbound connector source (a platform webhook mapped by a catalog connector). Secrets are sealed server-side and never read back. Any change re-registers it.",
		fields: []field{
			{tf: "connector", api: "connector", required: true, replace: true, desc: "Connector id from the published connector catalog (GET /api/v1/connectors/catalog), e.g. generic."},
			{tf: "source_key", api: "sourceKey", required: true, replace: true, desc: "Account or shop identifier."},
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property the events land in."},
			{tf: "secret", api: "secret", required: true, sensitive: true, writeOnly: true, replace: true, desc: "Webhook signing secret."},
			{tf: "api_token", api: "apiToken", sensitive: true, writeOnly: true, replace: true, desc: "API token for backfills."},
			{tf: "purposes", api: "purposes", kind: kStrings, replace: true, desc: "PURPOSE_* the events carry."},
			{tf: "mapping", api: "mapping", kind: kJSON, writeOnly: true, replace: true, desc: "Field mapping as a JSON object."},
		},
		id:     func(v vals) string { return sv(v, "connector") + "/" + sv(v, "sourceKey") },
		fromID: func(id string) vals { p := splitID(id, 2); return vals{"connector": p[0], "sourceKey": p[1]} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var rows []vals
			if err := c.Do(ctx, http.MethodGet, "connectors", nil, nil, &rows); err != nil {
				return nil, err
			}
			for _, r := range rows {
				if sv(r, "connector") == sv(v, "connector") && sv(r, "sourceKey") == sv(v, "sourceKey") && r["disabled"] != true {
					return r, nil
				}
			}
			return nil, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{"orgId": c.Org}
			for k, x := range v {
				if k != "$id" {
					body[k] = x
				}
			}
			return nil, c.Do(ctx, http.MethodPost, "connectors", nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "connectors/"+url.PathEscape(sv(v, "connector"))+"/"+url.PathEscape(sv(v, "sourceKey")), nil, nil, nil)
		},
	}
}

func jsonEqual(a, b any) bool {
	return fmt.Sprint(normalize(a)) == fmt.Sprint(normalize(b))
}
