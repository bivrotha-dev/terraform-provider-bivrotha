package provider

import (
	"context"
	"net/http"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// newSchemaSettingsResource: per event name, allowed schema changes, sensitive fields and the
// fields that describe an item, not the person (EV-4, EV-5, CS-59).
func newSchemaSettingsResource() resource.Resource {
	return &docResource{
		typ: "schema_settings",
		desc: "Schema settings of one event name: which schema changes are allowed (none, " +
			"minor, major) and which top-level attributes are sensitive, with the purposes allowed " +
			"to keep each (EV-4, EV-5), which fields describe an item, not the person (CS-59), and which " +
			"attributes make one fact so the edge drops a repeat of it (EV-18). Destroy restores the " +
			"defaults (major, nothing sensitive, every field describes the person, no unique_by, nothing " +
			"deprecated or renamed). deprecated, aliases, field_aliases and deprecated_fields rename and " +
			"retire an event or an attribute without breaking old senders (EV-60).",
		fields: []field{
			{tf: "event_name", api: "eventName", required: true, replace: true, desc: "Event name."},
			{tf: "property_id", api: "propertyId", replace: true, desc: "Property these settings are for (EV-57). Unset: org-wide. A property's own row of an event replaces the org's for that property. Changing it creates a new resource."},
			{tf: "compatibility", api: "compatibility", def: "major", desc: "none, minor or major."},
			{tf: "sensitive", api: "sensitive", kind: kJSON, desc: "Attribute -> purposes allowed " +
				"to keep it (an empty list drops it for every purpose); use jsonencode."},
			{tf: "subject_matter", api: "subjectMatter", kind: kJSON, desc: "Attribute path -> " +
				"\"item\": the field describes a thing (a listing title), so a sensitive word in it " +
				"keeps the event and nothing is inferred from the field. Top-level names or dotted " +
				"paths, array items without an index (items.title); event_name \"*\" is the " +
				"default for every event. Use jsonencode."},
			{tf: "unique_by", api: "uniqueBy", kind: kStrings, desc: "Up to 5 top-level attributes " +
				"(required scalar fields of the event's schema) whose values make one fact: the edge " +
				"gives every event of this name a dedupe key from them, and a second event with the " +
				"same key is a duplicate of the first (EV-18)."},
			{tf: "deprecated", api: "deprecated", kind: kJSON, desc: "The event is on its way out: " +
				"{since, sunset, replacement} (ISO date-times; use jsonencode). Senders get a deprecated " +
				"warning from since; after sunset the use follows the schema mode (EV-60)."},
			{tf: "aliases", api: "aliases", kind: kStrings, desc: "Old event names that now mean this " +
				"event (at most 20): the edge stores a send under one of them under this name and warns " +
				"renamed:use_<name> (EV-60)."},
			{tf: "field_aliases", api: "fieldAliases", kind: kJSON, desc: "Old top-level attribute -> " +
				"new attribute (at most 50), moved by the edge when the new one is absent. Use jsonencode."},
			{tf: "deprecated_fields", api: "deprecatedFields", kind: kJSON, desc: "Attribute -> " +
				"{since, sunset, replacement} for attributes on their way out (at most 50). Use jsonencode."},
			{tf: "interest_signal", api: "interestSignal", def: "normal", desc: "How much events of " +
				"this name build interest (PF-18): none, weak, normal or strong. none keeps the " +
				"event and builds no interest, session or action (a listing created by a seller)."},
			{tf: "interest_signal_by_role", api: "interestSignalByRole", kind: kJSON, desc: "context.role " +
				"-> none, weak, normal or strong, overriding interest_signal for that role. Roles " +
				"staff and support build no interest unless set here. Use jsonencode."},
			{tf: "aspects", api: "aspects", desc: "How this event's fields are read as aspects (PF-38): " +
				"auto, explicit (only full aspect keys and schema fields annotated x-aspect) or off " +
				"(nothing). Unset follows the property's aspects_mode."},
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
			if v["subjectMatter"] != nil {
				body["subjectMatter"] = v["subjectMatter"]
			}
			// the plan is the whole list: leaving unique_by out clears it
			body["uniqueBy"] = []any{}
			if v["uniqueBy"] != nil {
				body["uniqueBy"] = v["uniqueBy"]
			}
			if v["interestSignal"] != nil {
				body["interestSignal"] = v["interestSignal"]
			}
			if v["interestSignalByRole"] != nil {
				body["interestSignalByRole"] = v["interestSignalByRole"]
			}
			// the plan is the whole row: what the config leaves out is cleared (EV-60)
			body["deprecated"] = v["deprecated"]
			body["aliases"] = []any{}
			if v["aliases"] != nil {
				body["aliases"] = v["aliases"]
			}
			body["fieldAliases"], body["deprecatedFields"] = vals{}, vals{}
			if v["fieldAliases"] != nil {
				body["fieldAliases"] = v["fieldAliases"]
			}
			if v["deprecatedFields"] != nil {
				body["deprecatedFields"] = v["deprecatedFields"]
			}
			// unset sends null: the event follows the property's mode
			body["aspects"] = v["aspects"]
			return nil, c.Do(ctx, http.MethodPut, "schemas/settings", nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			body := vals{"eventName": sv(v, "eventName"), "compatibility": "major", "sensitive": vals{}, "subjectMatter": vals{}, "uniqueBy": []any{}, "interestSignal": "normal", "interestSignalByRole": vals{},
				"deprecated": nil, "aliases": []any{}, "fieldAliases": vals{}, "deprecatedFields": vals{}, "aspects": nil}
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
				"eventName":            name,
				"compatibility":        r["compatibility"],
				"sensitive":            r["sensitive"],
				"subjectMatter":        r["subjectMatter"],
				"interestSignal":       r["interestSignal"],
				"interestSignalByRole": r["interestSignalByRole"],
				"aspects":              r["aspects"],
			}
			if property != "" {
				out["propertyId"] = property
			}
			// an empty list reads as unset, so a config without unique_by plans no change
			if u, ok := r["uniqueBy"].([]any); ok && len(u) > 0 {
				out["uniqueBy"] = u
			}
			// empty reads as unset, so a config without them plans no change (EV-60)
			if d, ok := r["deprecated"].(map[string]any); ok && len(d) > 0 {
				out["deprecated"] = d
			}
			if a, ok := r["aliases"].([]any); ok && len(a) > 0 {
				out["aliases"] = a
			}
			for _, k := range []string{"fieldAliases", "deprecatedFields"} {
				if m, ok := r[k].(map[string]any); ok && len(m) > 0 {
					out[k] = m
				}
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
