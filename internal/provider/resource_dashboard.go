package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newDashboardResource() resource.Resource {
	return &docResource{
		typ:  "dashboard",
		desc: "An analytics dashboard (AN-6): saved reports shown together, in the order listed. Destroy deletes the dashboard, not its reports.",
		fields: []field{
			{tf: "name", api: "name", required: true, desc: "Dashboard name (up to 120 characters)."},
			{tf: "description", api: "description", def: "", desc: "Free text."},
			{tf: "report_ids", api: "reportIds", kind: kStrings, required: true, desc: "Ids of the reports, in order."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "analytics/dashboards", nil, "id", sv(v, "$id"))
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			body := without(v, "$id")
			body["orgId"] = c.Org
			var out vals
			if prior == nil {
				err := c.Do(ctx, http.MethodPost, "analytics/dashboards", nil, body, &out)
				return out, err
			}
			err := c.Do(ctx, http.MethodPatch, "analytics/dashboards/"+url.PathEscape(sv(v, "$id")), nil, body, &out)
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "analytics/dashboards/"+url.PathEscape(sv(v, "$id")), nil, nil, nil)
		},
	}
}
