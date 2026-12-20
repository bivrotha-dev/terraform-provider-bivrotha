package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newJourneyResource() resource.Resource {
	publish := func(ctx context.Context, c *Client, id string, v, prior vals) error {
		if d := v["definition"]; d != nil && !jsonEqual(journeyCamel(d), journeyCamel(prior["definition"])) {
			if err := c.Do(ctx, http.MethodPost, "journeys/"+id+"/publish", nil, vals{"orgId": c.Org, "definition": d}, nil); err != nil {
				return err
			}
		}
		if st := v["status"]; st != nil && st != prior["status"] {
			return c.Do(ctx, http.MethodPost, "journeys/"+id+"/status", nil, vals{"orgId": c.Org, "status": st}, nil)
		}
		return nil
	}
	return &docResource{
		typ:        "journey",
		desc:       "A journey. A changed definition publishes the next immutable version. Destroy pauses it (journeys keep their history).",
		deleteNote: "Journeys cannot be deleted; it was paused.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Journey name."},
			{tf: "status", api: "status", desc: "draft, live or paused."},
			{tf: "definition", api: "definition", kind: kJSON, desc: "Journey definition (use jsonencode)."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			row, err := c.findIn(ctx, "journeys", url.Values{"case": {"camel"}}, "id", sv(v, "$id"))
			// The API answers in camelCase; a definition that says the same in the state's own
			// spelling keeps that spelling, so a file written either way plans no change.
			if row != nil && v["definition"] != nil && jsonEqual(journeyCamel(v["definition"]), journeyCamel(row["definition"])) {
				row["definition"] = v["definition"]
			}
			return row, err
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			id := sv(v, "$id")
			if prior == nil {
				var r vals
				if err := c.Do(ctx, http.MethodPost, "journeys", nil, vals{"orgId": c.Org, "name": v["name"]}, &r); err != nil {
					return nil, err
				}
				id, prior = sv(r, "id"), vals{}
			}
			return vals{"id": id}, publish(ctx, c, id, v, prior)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodPost, "journeys/"+sv(v, "$id")+"/status", nil, vals{"orgId": c.Org, "status": "paused"}, nil)
		},
	}
}
