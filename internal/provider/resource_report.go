package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newReportResource() resource.Resource {
	return &docResource{
		typ:  "report",
		desc: "A saved analytics report (AN-6): the definition POST /analytics/reports takes, and an optional email schedule. Destroy deletes the report.",
		fields: []field{
			{tf: "name", api: "name", required: true, desc: "Report name (up to 120 characters)."},
			{tf: "description", api: "description", def: "", desc: "Free text."},
			{tf: "definition", api: "definition", kind: kJSON, required: true, desc: "The report as JSON (use `jsonencode`)."},
			{tf: "schedule", api: "schedule", kind: kJSON, desc: "JSON `{...}` of when and to whom the report is emailed; unset = never."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "analytics/reports", nil, "id", sv(v, "$id"))
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			body := without(v, "$id")
			body["orgId"] = c.Org
			var out vals
			if prior == nil {
				err := c.Do(ctx, http.MethodPost, "analytics/reports", nil, body, &out)
				return out, err
			}
			if v["schedule"] == nil && prior["schedule"] != nil {
				body["schedule"] = nil // a removed schedule is sent as null
			}
			err := c.Do(ctx, http.MethodPatch, "analytics/reports/"+url.PathEscape(sv(v, "$id")), nil, body, &out)
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "analytics/reports/"+url.PathEscape(sv(v, "$id")), nil, nil, nil)
		},
	}
}
