package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// monitorEventFields are the settings only an event_volume monitor has.
var monitorEventFields = []string{"event", "propertyId", "rule", "factor", "windowHours", "minBaseline"}

func newAnalyticsMonitorResource() resource.Resource {
	return &docResource{
		typ: "analytics_monitor",
		desc: "A monitor that alerts when something changes (AN-7, RC-89): the volume of an event (metric event_volume: it drops to zero or spikes), " +
			"or the quality of recommendations (rec_fallback_share, rec_ctr_drop, catalog_stale, rec_fold_late). " +
			"It is checked every 5 minutes and alerts once when it changes into an alerting state.",
		fields: []field{
			{tf: "name", api: "name", required: true, desc: "Monitor name."},
			{tf: "metric", api: "metric", def: "event_volume", desc: "event_volume, rec_fallback_share, rec_ctr_drop, catalog_stale or rec_fold_late."},
			{tf: "params", api: "params", kind: kJSON, def: "{}", desc: "The metric's settings as JSON (use jsonencode): rec_fallback_share {slot, threshold 0..1, windowHours, minAnswers, fallback}; rec_ctr_drop {slot, strategy, dropPct 1..100, minShown}; catalog_stale {catalog, minutes 5..10080}; rec_fold_late {minutes 10..1440}. Empty for event_volume."},
			{tf: "event", api: "event", desc: "event_volume only: the event name watched."},
			{tf: "property_id", api: "propertyId", desc: "event_volume only: only events of this property."},
			{tf: "rule", api: "rule", def: "both", desc: "event_volume only: drop_to_zero, spike or both."},
			{tf: "factor", api: "factor", kind: kNumber, def: float64(2), desc: "event_volume only: a spike is this many times the usual volume (1.1-100)."},
			{tf: "window_hours", api: "windowHours", kind: kNumber, def: float64(1), desc: "event_volume only: window size in hours, 1-24."},
			{tf: "min_baseline", api: "minBaseline", kind: kNumber, def: float64(5), desc: "event_volume only: a usual volume below this is too quiet to judge."},
			{tf: "channels", api: "channels", kind: kJSON, required: true, desc: "Where alerts go as JSON (use jsonencode): a list of {kind = \"email\", to} or {kind = \"webhook\", url}, 1-10."},
			{tf: "paused", api: "paused", kind: kBool, def: false, desc: "Stops checks and alerts while true."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "analytics/monitors", nil, "id", sv(v, "$id"))
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			metric := sv(v, "metric")
			body := vals{"orgId": c.Org, "name": v["name"], "channels": v["channels"]}
			if metric == "event_volume" || metric == "" {
				for _, k := range monitorEventFields {
					if x, ok := v[k]; ok && x != nil {
						body[k] = x
					}
				}
			} else {
				body["params"] = v["params"]
			}
			var out vals
			if prior == nil {
				body["metric"] = metric
				if err := c.Do(ctx, http.MethodPost, "analytics/monitors", nil, body, &out); err != nil {
					return nil, err
				}
				if p, _ := v["paused"].(bool); p {
					err := c.Do(ctx, http.MethodPatch, "analytics/monitors/"+sv(out, "id"), nil, vals{"orgId": c.Org, "paused": true}, &out)
					return out, err
				}
				return out, nil
			}
			body["metric"] = metric
			body["paused"] = v["paused"]
			err := c.Do(ctx, http.MethodPatch, "analytics/monitors/"+sv(v, "$id"), nil, body, &out)
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "analytics/monitors/"+sv(v, "$id"), nil, nil, nil)
		},
	}
}
