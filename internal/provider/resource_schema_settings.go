package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// newSchemaSettingsResource: per event name, allowed schema changes, sensitive fields and the
// fields that describe an item, not the person (EV-4, EV-5, CS-59).
func newSchemaSettingsResource() resource.Resource {
	return &docResource{
		typ: "schema_settings",
		desc: "Schema settings of one event name: which schema changes are allowed (none, " +
			"minor, major) and which top-level attributes are sensitive, with the purposes allowed " +
			"to keep each (EV-4, EV-5), and which fields describe an item, not the person (CS-59). " +
			"Destroy restores the defaults (major, nothing sensitive, every field describes the person).",
		fields: []field{
			{tf: "event_name", api: "eventName", required: true, replace: true, desc: "Event name."},
			{tf: "compatibility", api: "compatibility", def: "major", desc: "none, minor or major."},
			{tf: "sensitive", api: "sensitive", kind: kJSON, desc: "Attribute -> purposes allowed " +
				"to keep it (an empty list drops it for every purpose); use jsonencode."},
			{tf: "subject_matter", api: "subjectMatter", kind: kJSON, desc: "Attribute path -> " +
				"\"item\": the field describes a thing (a listing title), so a sensitive word in it " +
				"keeps the event and nothing is inferred from the field. Top-level names or dotted " +
				"paths, array items without an index (items.title); event_name \"*\" is the " +
				"default for every event. Use jsonencode."},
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
			if v["subjectMatter"] != nil {
				body["subjectMatter"] = v["subjectMatter"]
			}
			return nil, c.Do(ctx, http.MethodPut, "schemas/settings", nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			body := vals{"eventName": sv(v, "eventName"), "compatibility": "major",
				"sensitive": vals{}, "subjectMatter": vals{}}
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
				"subjectMatter": r["subjectMatter"],
			}
		}
	}
	return nil
}
