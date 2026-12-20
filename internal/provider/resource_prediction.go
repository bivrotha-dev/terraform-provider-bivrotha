package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newPredictionResource() resource.Resource {
	return &docResource{
		typ:  "prediction",
		desc: "A prediction model spec. An edit clears the trained weights so the next run retrains. Destroy retires it.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Model name."},
			{tf: "features", api: "features", kind: kStrings, desc: "Feature names; required unless source is external."},
			{tf: "purpose", api: "purpose", required: true, desc: "PURPOSE_* the model serves."},
			{tf: "l2", api: "l2", kind: kNumber, def: 0.01, desc: "L2 regularisation."},
			{tf: "learning_rate", api: "learning_rate", kind: kNumber, def: 0.5, desc: "Learning rate."},
			{tf: "epochs", api: "epochs", kind: kNumber, def: 200.0, desc: "Training epochs."},
			{tf: "holdout_pct", api: "holdout_pct", kind: kNumber, def: 20.0, desc: "Holdout percent."},
			{tf: "min_examples", api: "min_examples", kind: kNumber, def: 100.0, desc: "Minimum training examples."},
			{tf: "unit", api: "unit", def: "person", desc: "What is scored: person (default) or group (from the events that name each group)."},
			{tf: "group_kind", api: "group_kind", desc: "Kind of group (the API calls it groupKind); required when unit is group."},
			{tf: "kind", api: "kind", desc: "What the model predicts: value (an amount or days, needs target), next_event (which of classes comes first) or uplift (how much a journey with a holdout raises its goal, needs uplift). Leave it out for the default yes-or-no model; the other kinds score people only."},
			{tf: "target", api: "target", kind: kJSON, desc: "kind value: what to predict as JSON (use jsonencode): {type = \"sum\", event, path} adds up the numeric property path of event over the horizon (30 days unless the spec says otherwise), or {type = \"days_to_next\", event}."},
			{tf: "classes", api: "classes", kind: kStrings, desc: "kind next_event: 2 to 20 events; the model says which comes first within horizon_days (none when none does)."},
			{tf: "uplift", api: "uplift", kind: kJSON, desc: "kind uplift: {journey_id, goal_event} as JSON (use jsonencode). The journey must have holdout_pct."},
			{tf: "label", api: "label", kind: kJSON, desc: "What the model predicts as JSON (use jsonencode): {any_of = [{event, where = [{path, op, value}]}], absent}. Positive when the person does any listed event (with its conditions) within the horizon, or none of them with absent. Leave it out to keep label_event."},
			{tf: "anchor_event", api: "anchor_event", desc: "Score each person from their own first occurrence of this event (or the milestone of this key) instead of from the same moment for everyone; needs anchor_observe_hours. A binary person model only."},
			{tf: "anchor_observe_hours", api: "anchor_observe_hours", kind: kNumber, desc: "With anchor_event: the hours after the anchor that the features are read from (1 to 720); a person is scored once this window has closed, while the horizon is still open."},
			{tf: "source", api: "source", desc: "Set to external for scores you compute yourself and upload with PUT /api/v1/predictions/{name}/scores: the model is never trained and needs only purpose, card and, optionally, stale_after_days."},
			{tf: "card", api: "card", kind: kJSON, desc: "source external: what the scores are, as JSON (use jsonencode): {target, description, owner, version, metrics, url}; target is required."},
			{tf: "stale_after_days", api: "stale_after_days", kind: kNumber, desc: "source external: days after which a score that was not uploaded again is deleted (1 to 365, default 30)."},
			{tf: "population_audience_id", api: "population_audience_id", desc: "Id of the audience the model trains and scores on (training uses who was in it at the cut-off). Leave it out for everyone with events."},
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
			// the API stores {audience_id} (or an older bare id); the resource exposes the id
			if id := populationID(spec["population"]); id != "" {
				out["population_audience_id"] = id
			}
			delete(out, "population")
			// the API stores {event, observe_hours}; the resource exposes the two parts
			if an, ok := spec["anchor"].(map[string]any); ok {
				out["anchor_event"], out["anchor_observe_hours"] = an["event"], an["observe_hours"]
			}
			delete(out, "anchor")
			return out, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			spec := vals{}
			for k, x := range v {
				if k != "$id" {
					spec[k] = x
				}
			}
			if id, ok := spec["population_audience_id"]; ok {
				delete(spec, "population_audience_id")
				spec["population"] = vals{"audience_id": id}
			}
			if ev, ok := spec["anchor_event"]; ok {
				hours := spec["anchor_observe_hours"]
				delete(spec, "anchor_event")
				delete(spec, "anchor_observe_hours")
				spec["anchor"] = vals{"event": ev, "observe_hours": hours}
			}
			if spec["source"] == "external" { // PF-96: the model is defined by name, never by a template or a trained spec
				delete(spec, "features")
				spec["orgId"] = c.Org
				return nil, c.Do(ctx, http.MethodPut, "predictions/"+url.PathEscape(sv(v, "name")), nil, spec, nil)
			}
			return nil, c.Do(ctx, http.MethodPost, "predictions", nil, vals{"orgId": c.Org, "spec": spec}, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "predictions", q("name", sv(v, "name")), nil, nil)
		},
	}
}

// populationID reads a stored population: {audience_id} or the older bare audience id.
func populationID(p any) string {
	switch x := p.(type) {
	case string:
		return x
	case map[string]any:
		if id, ok := x["audience_id"].(string); ok {
			return id
		}
	}
	return ""
}
