package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newPreferenceDefinitionResource() resource.Resource {
	return &docResource{
		typ:  "preference_definition",
		desc: "A custom preference key (PREF-3). The standard keys are built in and not managed here.",
		fields: []field{
			{tf: "key", api: "key", required: true, replace: true, desc: "Preference key."},
			{tf: "type", api: "type", required: true, desc: "boolean, string, number or enum."},
			{tf: "allowed", api: "allowed", kind: kStrings, desc: "Allowed values (enum)."},
			{tf: "description", api: "description", def: "", desc: "What the preference means."},
			{tf: "match_field", api: "match_field", desc: "Item field the key is matched against (string_list or enum_list): id, brand, category, owner, locale, currency or attributes.<key>. Set with match_effect."},
			{tf: "match_effect", api: "match_effect", desc: "exclude drops an item whose field is one of the person's values; boost ranks it higher (needs consent)."},
		},
		id:     func(v vals) string { return sv(v, "key") },
		fromID: func(id string) vals { return vals{"key": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r struct {
				Custom []map[string]any `json:"custom"`
			}
			if err := c.Do(ctx, http.MethodGet, "preferences/definitions", nil, nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			for _, row := range r.Custom {
				if sv(row, "key") == sv(v, "key") {
					// the API nests the binding; the resource has it flat
					if m, ok := row["match"].(map[string]any); ok {
						row["match_field"], row["match_effect"] = m["field"], m["effect"]
					}
					return row, nil
				}
			}
			return nil, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := without(v, "match_field", "match_effect")
			if body["allowed"] == nil {
				body["allowed"] = []any{}
			}
			if f, e := sv(v, "match_field"), sv(v, "match_effect"); f != "" || e != "" {
				body["match"] = map[string]any{"field": f, "effect": e}
			}
			return nil, c.Do(ctx, http.MethodPut, "preferences/definitions", nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "preferences/definitions", q("key", sv(v, "key")), nil, nil)
		},
	}
}
