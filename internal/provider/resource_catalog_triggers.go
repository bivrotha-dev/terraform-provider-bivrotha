package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// RC-93: the org's catalog triggers, one set per org (GET/PUT /catalogs/triggers).
func newCatalogTriggersResource() resource.Resource {
	return &docResource{
		typ: "catalog_triggers",
		desc: "The org's catalog triggers (RC-93, one per org): the events item_price_dropped, item_back_in_stock, " +
			"item_sold, new_item_from_followed_owner and item_matched, each switched on or off with its audience " +
			"and cap. A trigger the config does not name is left as it is; one named with a setting left out has " +
			"that setting's default. Switching one on starts it at the newest catalog change. Destroy switches the " +
			"triggers the config named off.",
		fields: []field{
			{tf: "triggers", api: "triggers", kind: kJSON, required: true, desc: "Trigger name -> {enabled (required), " +
				"catalogs, interactions, windowDays, minDropPct (item_price_dropped only), purpose, cap {max, perSecs}}. " +
				"Use jsonencode."},
			{tf: "subject_cap", api: "subjectCap", kind: kJSON, desc: "Most events of all triggers together per person: " +
				"{max, perSecs}. Default 5 a day. Use jsonencode."},
		},
		id: func(vals) string { return "catalog_triggers" },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r vals
			if err := c.Do(ctx, http.MethodGet, "catalogs/triggers", nil, nil, &r); err != nil {
				return nil, err
			}
			out := vals{"triggers": triggersRead(r, v["triggers"])}
			if v["subjectCap"] != nil && r["subjectCap"] != nil {
				out["subjectCap"] = r["subjectCap"]
			}
			return out, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{"orgId": c.Org, "triggers": v["triggers"]}
			if v["subjectCap"] != nil {
				body["subjectCap"] = v["subjectCap"]
			}
			return nil, c.Do(ctx, http.MethodPut, "catalogs/triggers", nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			off := map[string]any{}
			for name := range asTable(v["triggers"]) {
				off[name] = map[string]any{"enabled": false}
			}
			if len(off) == 0 {
				return nil
			}
			return c.Do(ctx, http.MethodPut, "catalogs/triggers", nil, vals{"orgId": c.Org, "triggers": off}, nil)
		},
	}
}

// triggersRead is the live state of the triggers the config names, and in each only the settings it
// names (plus enabled), so a setting left at its default shows no diff.
func triggersRead(r vals, named any) map[string]any {
	live, _ := r["triggers"].(map[string]any)
	out := map[string]any{}
	for name, want := range asTable(named) {
		t, _ := live[name].(map[string]any)
		settings, _ := t["settings"].(map[string]any)
		one := map[string]any{"enabled": t["enabled"]}
		for k := range want {
			if k == "enabled" {
				continue
			}
			if x, ok := settings[k]; ok {
				one[k] = x
			}
		}
		out[name] = one
	}
	return out
}
