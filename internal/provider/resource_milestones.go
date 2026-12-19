package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newMilestonesResource() resource.Resource {
	put := func(ctx context.Context, c *Client, v vals) error {
		body := vals{"milestones": []any{}}
		if x, ok := v["milestones"]; ok && x != nil {
			body["milestones"] = x
		}
		if x, ok := v["stageAspect"]; ok && x != nil && x != "" {
			body["stageAspect"] = x
		}
		return c.Do(ctx, http.MethodPut, "milestones", nil, body, nil)
	}
	return &docResource{
		typ:  "milestones",
		desc: "The org's milestones (MK-18): first-time events in stage order. The list replaces the saved one. Destroy removes every milestone.",
		fields: []field{
			{tf: "stage_aspect", api: "stageAspect", desc: "An enum aspect that holds the stage, e.g. account.onboarding_stage."},
			{tf: "milestones", api: "milestones", kind: kJSON, required: true, desc: "JSON list, in stage order, of {key, event, where, aspect, stageValue, scope}."},
		},
		id: func(vals) string { return "milestones" },
		read: func(ctx context.Context, c *Client, _ vals) (vals, error) {
			var r vals
			return r, c.Do(ctx, http.MethodGet, "milestones", nil, nil, &r)
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) { return nil, put(ctx, c, v) },
		del: func(ctx context.Context, c *Client, _ vals) error {
			return put(ctx, c, vals{})
		},
	}
}
