package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newPreferenceDefinitionResource() resource.Resource {
	return &docResource{
		typ:  "preference_definition",
		desc: "A preference key: a custom key (PREF-3), or the settings row of a standard key (label, translations, group, order, max_items, inference). A standard key's type is built in.",
		fields: []field{
			{tf: "key", api: "key", required: true, replace: true, desc: "Preference key."},
			{tf: "type", api: "type", required: true, desc: "string, number, boolean, string_list, enum, enum_list, price_band, price_band_list, number_range, object_list, size_list, topic_matrix or timestamp. For a standard key, its built-in type."},
			{tf: "allowed", api: "allowed", kind: kStrings, desc: "Allowed values (enum, enum_list)."},
			{tf: "description", api: "description", def: "", desc: "What the preference means."},
			{tf: "match", api: "match", kind: kJSON, desc: "Binds the key to an item field so recommend can rank by it, as JSON (use jsonencode): {field = \"attributes.style\", mode = \"lift\", weight = 0.5}. field is id, brand, category, owner, locale, currency or attributes.<key>; mode lift, filter or exclude (exclude needs a string_list or enum_list key and applies without consent; {field, effect = \"exclude\"|\"boost\"} is accepted as mode exclude|lift). Unset: the key does not rank."},
			{tf: "label", api: "label", def: "", desc: "What the preference centre calls the key (at most 120 characters)."},
			{tf: "labels", api: "labels", kind: kJSON, desc: "Translations of the label as JSON (use jsonencode): {de = \"Passform\"}. BCP 47 tag -> text, at most 50 languages."},
			{tf: "display_group", api: "displayGroup", def: "", desc: "Heading the preference centre lists the key under (at most 64 characters)."},
			{tf: "order", api: "order", kind: kNumber, def: float64(0), desc: "Position within the group; lower first."},
			{tf: "max_items", api: "maxItems", kind: kNumber, desc: "List types: most entries a value may hold, 1 to 100. Unset: 100."},
			{tf: "fields", api: "fields", kind: kJSON, desc: "object_list only, as JSON (use jsonencode): 1 to 20 entries of {name, type = string|number|boolean|enum, allowed, required, label, labels}."},
			{tf: "infer", api: "infer", desc: "category, brand and size only: off or from_interest (read the value from the person's interests when nothing is stored). Unset: category from_interest, brand and size off."},
			{tf: "min_score", api: "minScore", kind: kNumber, desc: "With infer: the lowest interest score used, 0 to 1. Unset: 0."},
			{tf: "purge_on_destroy", api: "purgeOnDestroy", kind: kBool, def: false, writeOnly: true, desc: "On destroy, also delete the values people stored for the key (each gets a history row). false: destroy fails with 409 preference_in_use while any exist."},
		},
		id:     func(v vals) string { return sv(v, "key") },
		fromID: func(id string) vals { return vals{"key": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r struct {
				Custom   []map[string]any          `json:"custom"`
				Standard map[string]map[string]any `json:"standard"`
			}
			if err := c.Do(ctx, http.MethodGet, "preferences/definitions", nil, nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			for _, row := range r.Custom {
				if sv(row, "key") == sv(v, "key") {
					return row, nil
				}
			}
			// a standard key is listed with or without a settings row; only a stored row is the resource
			if row, ok := r.Standard[sv(v, "key")]; ok {
				if s, _ := row["settings"].(map[string]any); s != nil && s["configured"] == true {
					row["key"] = sv(v, "key")
					row["infer"] = s["infer"]
					row["minScore"] = s["minScore"]
					return row, nil
				}
			}
			return nil, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := without(v, "purgeOnDestroy")
			if body["allowed"] == nil {
				body["allowed"] = []any{}
			}
			return nil, c.Do(ctx, http.MethodPut, "preferences/definitions", nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			query := q("key", sv(v, "key"))
			if p, _ := v["purgeOnDestroy"].(bool); p {
				query.Set("purge", "1")
			}
			return c.Do(ctx, http.MethodDelete, "preferences/definitions", query, nil, nil)
		},
	}
}
