package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// newSchemaSettingsResource: per event name, allowed schema changes and sensitive fields (EV-4,
// EV-5).
func newSchemaSettingsResource() resource.Resource {
	return &docResource{
		typ: "schema_settings",
		desc: "Schema settings of one event name: which schema changes are allowed (none, " +
			"minor, major) and which top-level attributes are sensitive, with the purposes allowed " +
			"to keep each (EV-4, EV-5), and which attributes make one fact so the edge drops a repeat of it " +
			"(EV-18). Destroy restores the defaults (major, nothing sensitive, no unique_by).",
		fields: []field{
			{tf: "event_name", api: "eventName", required: true, replace: true, desc: "Event name."},
			{tf: "compatibility", api: "compatibility", def: "major", desc: "none, minor or major."},
			{tf: "sensitive", api: "sensitive", kind: kJSON, desc: "Attribute -> purposes allowed " +
				"to keep it (an empty list drops it for every purpose); use jsonencode."},
			{tf: "unique_by", api: "uniqueBy", kind: kStrings, desc: "Up to 5 top-level attributes " +
				"(required scalar fields of the event's schema) whose values make one fact: the edge " +
				"gives every event of this name a dedupe key from them, and a second event with the " +
				"same key is a duplicate of the first (EV-18)."},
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
			// the plan is the whole list: leaving unique_by out clears it
			body["uniqueBy"] = []any{}
			if v["uniqueBy"] != nil {
				body["uniqueBy"] = v["uniqueBy"]
			}
			return nil, c.Do(ctx, http.MethodPut, "schemas/settings", nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			body := vals{"eventName": sv(v, "eventName"), "compatibility": "major", "sensitive": vals{}, "uniqueBy": []any{}}
			return c.Do(ctx, http.MethodPut, "schemas/settings", nil, body, nil)
		},
	}
}

// schemaSettingsRow picks the event's row from GET /schemas/settings (nil: never saved).
func schemaSettingsRow(rows []map[string]any, name string) vals {
	for _, r := range rows {
		if r["eventName"] == name {
			out := vals{
				"eventName":     name,
				"compatibility": r["compatibility"],
				"sensitive":     r["sensitive"],
			}
			// an empty list reads as unset, so a config without unique_by plans no change
			if u, ok := r["uniqueBy"].([]any); ok && len(u) > 0 {
				out["uniqueBy"] = u
			}
			return out
		}
	}
	return nil
}
