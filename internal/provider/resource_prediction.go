package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newPredictionResource() resource.Resource {
	return &docResource{
		typ:  "prediction",
		desc: "A prediction model spec. An edit clears the trained weights so the next run retrains. Destroy retires it.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Model name."},
			{tf: "features", api: "features", kind: kStrings, required: true, desc: "Feature names."},
			{tf: "purpose", api: "purpose", required: true, desc: "PURPOSE_* the model serves."},
			{tf: "l2", api: "l2", kind: kNumber, def: 0.01, desc: "L2 regularisation."},
			{tf: "learning_rate", api: "learning_rate", kind: kNumber, def: 0.5, desc: "Learning rate."},
			{tf: "epochs", api: "epochs", kind: kNumber, def: 200.0, desc: "Training epochs."},
			{tf: "holdout_pct", api: "holdout_pct", kind: kNumber, def: 20.0, desc: "Holdout percent."},
			{tf: "min_examples", api: "min_examples", kind: kNumber, def: 100.0, desc: "Minimum training examples."},
			{tf: "unit", api: "unit", def: "person", desc: "What is scored: person (default) or group (from the events that name each group)."},
			{tf: "group_kind", api: "group_kind", desc: "Kind of group (the API calls it groupKind); required when unit is group."},
		},
		id:     func(v vals) string { return sv(v, "name") },
		fromID: func(id string) vals { return vals{"name": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			row, err := c.findIn(ctx, "predictions", nil, "name", sv(v, "name"))
			if row == nil || err != nil {
				return nil, err
			}
			spec, _ := row["spec"].(map[string]any)
			out := vals{"name": row["name"]}
			for k, x := range spec {
				out[k] = x
			}
			return out, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			spec := vals{}
			for k, x := range v {
				if k != "$id" {
					spec[k] = x
				}
			}
			return nil, c.Do(ctx, http.MethodPost, "predictions", nil, vals{"orgId": c.Org, "spec": spec}, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "predictions", q("name", sv(v, "name")), nil, nil)
		},
	}
}
