package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newRightsPolicyResource() resource.Resource {
	return &docResource{
		typ: "rights_policy",
		desc: "How requests that reach the platform directly (the public rights page, the regulator list) are handled for the org (one per org). " +
			"`auto` files the request at once; `notify_then_auto` files it after `auto_after_days` unless the controller decides first; " +
			"`controller_approves` never files without a decision. An org whose properties are all private can only use `controller_approves`.",
		deleteNote: "Destroy leaves the policy in place: an org with no policy gets the default of its role.",
		fields: []field{
			{tf: "mode", api: "mode", required: true, desc: "`auto`, `notify_then_auto` or `controller_approves`."},
			{tf: "auto_after_days", api: "autoAfterDays", kind: kNumber, def: float64(7), desc: "Days before `notify_then_auto` files the request (1 to 30)."},
			{tf: "due_soon_days", api: "dueSoonDays", kind: kNumber, def: float64(7), desc: "How many days before a deadline the reminder is sent (1 to 30)."},
			{tf: "contact_url", api: "contactUrl", def: "", desc: "An https page where people can reach the site; shown on the person's status page. Empty clears it."},
		},
		id: func(vals) string { return "rights_policy" },
		read: func(ctx context.Context, c *Client, _ vals) (vals, error) {
			var r vals
			if err := c.Do(ctx, http.MethodGet, "consent/rights-policy", nil, nil, &r); err != nil {
				return nil, err
			}
			if r["contactUrl"] == nil {
				r["contactUrl"] = ""
			}
			return r, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{"orgId": c.Org, "mode": v["mode"], "autoAfterDays": v["autoAfterDays"], "dueSoonDays": v["dueSoonDays"]}
			if u, _ := v["contactUrl"].(string); u != "" {
				body["contactUrl"] = u
			}
			return nil, c.Do(ctx, http.MethodPut, "consent/rights-policy", nil, body, nil)
		},
	}
}
