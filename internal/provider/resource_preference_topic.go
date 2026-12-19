package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// topics reads the whole registry; the API replaces it in one call, so every change reads, edits and
// writes it back (resources of one org that change in one apply run one at a time).
func topics(ctx context.Context, c *Client) ([]map[string]any, error) {
	var r struct {
		Topics []map[string]any `json:"topics"`
	}
	if err := c.Do(ctx, http.MethodGet, "preferences/topics", nil, nil, &r); err != nil {
		return nil, err
	}
	return r.Topics, nil
}

func putTopics(ctx context.Context, c *Client, rows []map[string]any) error {
	if rows == nil {
		rows = []map[string]any{}
	}
	return c.Do(ctx, http.MethodPut, "preferences/topics", nil, vals{"topics": rows}, nil)
}

func newPreferenceTopicResource() resource.Resource {
	return &docResource{
		typ: "preference_topic",
		desc: "A topic the preference centre offers (MK-89). People switch it on or off per channel; a journey " +
			"send step names it. A required topic is transactional: it ignores a pause and a topic opt-out. " +
			"Bivrotha sets no defaults: choose each channel yourself.",
		fields: []field{
			{tf: "key", api: "key", required: true, replace: true, desc: "Topic key: lower-case letters, digits and underscores, at most 48."},
			{tf: "label", api: "label", required: true, desc: "Name shown to people."},
			{tf: "description", api: "description", def: "", desc: "What the topic covers."},
			{tf: "defaults", api: "defaults", kind: kJSON, desc: "JSON object: channel (email, sms, push, in_app, chat) to the value for someone who stated no choice (use jsonencode)."},
			{tf: "required", api: "required", kind: kBool, def: false, desc: "Transactional topic (account security, order updates)."},
		},
		id:     func(v vals) string { return sv(v, "key") },
		fromID: func(id string) vals { return vals{"key": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			rows, err := topics(ctx, c)
			if err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			for _, row := range rows {
				if sv(row, "key") == sv(v, "key") {
					return row, nil
				}
			}
			return nil, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			rows, err := topics(ctx, c)
			if err != nil {
				return nil, err
			}
			row := map[string]any{
				"key": v["key"], "label": v["label"], "description": v["description"],
				"defaults": v["defaults"], "required": v["required"] == true,
			}
			if row["description"] == nil {
				row["description"] = ""
			}
			if row["defaults"] == nil {
				row["defaults"] = map[string]any{}
			}
			out := make([]map[string]any, 0, len(rows)+1)
			replaced := false
			for _, r := range rows {
				if sv(r, "key") == sv(v, "key") {
					out, replaced = append(out, row), true
					continue
				}
				out = append(out, r)
			}
			if !replaced {
				out = append(out, row)
			}
			return nil, putTopics(ctx, c, out)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			rows, err := topics(ctx, c)
			if err != nil {
				return err
			}
			out := make([]map[string]any, 0, len(rows))
			for _, r := range rows {
				if sv(r, "key") != sv(v, "key") {
					out = append(out, r)
				}
			}
			return putTopics(ctx, c, out)
		},
	}
}
