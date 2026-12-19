package provider

import (
	"context"
	"net/http"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// newSchemaSettingsResource: per event name, allowed schema changes and sensitive fields (EV-4,
// EV-5).
func newSchemaSettingsResource() resource.Resource {
	return &docResource{
		typ: "schema_settings",
		desc: "Schema settings of one event name: which schema changes are allowed (none, " +
			"minor, major) and which top-level attributes are sensitive, with the purposes allowed " +
			"to keep each (EV-4, EV-5). Destroy restores the defaults (major, nothing sensitive).",
		fields: []field{
			{tf: "event_name", api: "eventName", required: true, replace: true, desc: "Event name."},
			{tf: "property_id", api: "propertyId", replace: true, desc: "Property these settings are for (EV-57). Unset: org-wide. A property's own row of an event replaces the org's for that property. Changing it creates a new resource."},
			{tf: "compatibility", api: "compatibility", def: "major", desc: "none, minor or major."},
			{tf: "sensitive", api: "sensitive", kind: kJSON, desc: "Attribute -> purposes allowed " +
				"to keep it (an empty list drops it for every purpose); use jsonencode."},
		},
		id: func(v vals) string { return scopedID(sv(v, "propertyId"), sv(v, "eventName")) },
		fromID: func(id string) vals {
			p, name := splitScopedID(id)
			return vals{"eventName": name, "propertyId": p}
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var rows []map[string]any
			name, property := sv(v, "eventName"), sv(v, "propertyId")
			query := q("event", name)
			if property != "" {
				query.Set("propertyId", property)
			}
			err := c.Do(ctx, http.MethodGet, "schemas/settings", query, nil, &rows)
			if err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			return schemaSettingsRowFor(rows, name, property), nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{"eventName": sv(v, "eventName"), "compatibility": v["compatibility"]}
			if p := sv(v, "propertyId"); p != "" {
				body["propertyId"] = p
			}
			if v["sensitive"] != nil {
				body["sensitive"] = v["sensitive"]
			}
			return nil, c.Do(ctx, http.MethodPut, "schemas/settings", nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			body := vals{"eventName": sv(v, "eventName"), "compatibility": "major", "sensitive": vals{}}
			if p := sv(v, "propertyId"); p != "" {
				body["propertyId"] = p
			}
			return c.Do(ctx, http.MethodPut, "schemas/settings", nil, body, nil)
		},
	}
}

// schemaSettingsRow picks the event's org-wide row from GET /schemas/settings (nil: never saved).
func schemaSettingsRow(rows []map[string]any, name string) vals {
	return schemaSettingsRowFor(rows, name, "")
}

// schemaSettingsRowFor picks the event's row of one scope: the property's own (property set) or
// the org-wide one. With ?propertyId the API lists what is in force, so an event the property
// never saved shows the org's row, which is not this resource's state (nil).
func schemaSettingsRowFor(rows []map[string]any, name, property string) vals {
	for _, r := range rows {
		own, _ := r["propertyId"].(string)
		if r["eventName"] == name && own == property {
			out := vals{
				"eventName":     name,
				"compatibility": r["compatibility"],
				"sensitive":     r["sensitive"],
			}
			if property != "" {
				out["propertyId"] = property
			}
			return out
		}
	}
	return nil
}

// scopedID is the resource id of a per-property row: "<property>/<event>", or the event name alone
// when org-wide. Event names never contain a slash.
func scopedID(property, name string) string {
	if property == "" {
		return name
	}
	return property + "/" + name
}

func splitScopedID(id string) (property, name string) {
	if i := strings.Index(id, "/"); i >= 0 {
		return id[:i], id[i+1:]
	}
	return "", id
}
