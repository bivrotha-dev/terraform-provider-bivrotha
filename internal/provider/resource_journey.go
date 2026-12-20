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
			body := vals{"orgId": c.Org, "definition": d}
			// AJ-42: what happens to the people on older versions is a request of this publish, never read back
			if r, ok := v["running"].(string); ok && r != "" {
				body["running"] = r
			}
			if err := c.Do(ctx, http.MethodPost, "journeys/"+id+"/publish", nil, body, nil); err != nil {
				return err
			}
		}
		if st := v["status"]; st != nil && st != prior["status"] {
			// AJ-37: how to go live is a request, sent with the change of status and never read back
			body := vals{"orgId": c.Org, "status": st}
			if v["enrol_existing"] == true {
				body["enrolExisting"] = true
			}
			if r, ok := v["on_resume"].(string); ok && r != "" {
				body["onResume"] = r
			}
			return c.Do(ctx, http.MethodPost, "journeys/"+id+"/status", nil, body, nil)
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
			{tf: "running", api: "running", writeOnly: true, desc: "Only when `definition` changes: what happens to the people on older versions, `stay` (default), `move`, `restart` or `exit`. Used for that change only."},
			{tf: "version", api: "version", kind: kNumber, computed: true, desc: "The journey's current version number, read after each publish."},
			{tf: "enrol_existing", api: "enrolExisting", kind: kBool, writeOnly: true, desc: "Only when `status` changes to `live`: an audience entry that enrols on `enter` also enrols the members already in. Used for that change only."},
			{tf: "on_resume", api: "onResume", writeOnly: true, desc: "Only when a paused journey goes `live`: `continue` (default), `skip_missed` or `shift`. Used for that change only."},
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
			if err := publish(ctx, c, id, v, prior); err != nil {
				return nil, err
			}
			// the publish answers no version, so the computed `version` is read back from the journey
			row, err := c.findIn(ctx, "journeys", url.Values{"case": {"camel"}}, "id", id)
			if err != nil || row == nil {
				return vals{"id": id}, err
			}
			return vals{"id": id, "version": row["version"]}, nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodPost, "journeys/"+sv(v, "$id")+"/status", nil, vals{"orgId": c.Org, "status": "paused"}, nil)
		},
	}
}
