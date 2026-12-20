package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// monitorBody is the request body of a monitor. An event_volume monitor's target comes from whichever of
// event, source_id and key_id is set; a recommendation metric sends its params, and a source_id or key_id
// only for its silence check. A removed property, silent_minutes or active_hours is sent as null (the API
// keeps omitted fields).
func monitorBody(c *Client, v vals, prior vals) vals {
	metric, _ := v["metric"].(string)
	body := vals{"orgId": c.Org, "name": v["name"], "channels": v["channels"]}
	volume := metric == "" || metric == "event_volume"
	// event_volume, report_value and audience_size are compared with a baseline; the other metrics breach a threshold
	compared := volume || metric == "report_value" || metric == "audience_size"
	if !compared {
		body["metric"] = metric
		body["params"] = v["params"]
	} else {
		body["rule"], body["factor"], body["windowMinutes"], body["minBaseline"] = v["rule"], v["factor"], v["windowMinutes"], v["minBaseline"]
		for _, k := range []string{"baseline", "notifyRecovery"} {
			if v[k] != nil {
				body[k] = v[k]
			}
		}
		if v["dropFactor"] != nil {
			body["dropFactor"] = v["dropFactor"]
		} else if prior != nil && prior["dropFactor"] != nil {
			body["dropFactor"] = nil
		}
		switch {
		case !volume:
			body["metric"] = metric
			body["source"] = v["source"]
		case prior != nil:
			body["metric"] = "event_volume"
		}
		if v["filters"] != nil {
			body["filters"] = v["filters"]
		} else if prior != nil && prior["filters"] != nil {
			body["filters"] = []any{}
		}
	}
	switch {
	case v["sourceId"] != nil:
		body["target"] = vals{"type": "source", "sourceId": v["sourceId"]}
	case v["keyId"] != nil:
		body["target"] = vals{"type": "key", "keyId": v["keyId"]}
	case volume:
		body["target"] = vals{"type": "event", "event": v["event"]}
	}
	keys := []string{"silentMinutes", "activeHours"}
	if volume {
		keys = append(keys, "propertyId")
	}
	for _, k := range keys {
		if v[k] != nil {
			body[k] = v[k]
		} else if prior != nil && prior[k] != nil {
			body[k] = nil
		}
	}
	if prior != nil && v["paused"] != nil {
		body["paused"] = v["paused"]
	}
	return body
}

func newMonitorResource() resource.Resource {
	return &docResource{
		typ: "monitor",
		desc: "A monitor (OP-85, RC-89). With metric event_volume (the default) it alerts when an event, a source or an API key drops to zero, " +
			"spikes, or goes silent (no event for silent_minutes); watch exactly one of event, source_id and key_id. With a recommendation " +
			"metric (rec_fallback_share, rec_ctr_drop, catalog_stale, rec_fold_late) it alerts on the quality of recommendations; source_id " +
			"or key_id with silent_minutes then adds a silence check. active_hours limits any monitor to some UTC hours. Windows start at " +
			"5 minutes; monitors on a source or key and silent monitors are checked every minute. With metric report_value (a saved report's value) or " +
			"audience_size (an audience's member count) the monitor reads its source, with windows up to 10080 minutes; these and monitors with " +
			"filters are checked every 15 minutes. It sends a message when it returns to normal (notify_recovery). Destroy deletes the monitor and its alert history.",
		fields: []field{
			{tf: "name", api: "name", required: true, desc: "Monitor name (up to 120 characters)."},
			{tf: "metric", api: "metric", def: "event_volume", desc: "event_volume, report_value, audience_size, rec_fallback_share, rec_ctr_drop, catalog_stale or rec_fold_late."},
			{tf: "params", api: "params", kind: kJSON, def: "{}", desc: "The recommendation metric's settings as JSON (use jsonencode): rec_fallback_share {slot, threshold 0..1, windowHours, minAnswers, fallback}; rec_ctr_drop {slot, strategy, dropPct 1..100, minShown}; catalog_stale {catalog, minutes 5..10080}; rec_fold_late {minutes 10..1440}. Empty for event_volume."},
			{tf: "event", api: "event", desc: "event_volume: the event name to watch. Set exactly one of event, source_id and key_id."},
			{tf: "source_id", api: "sourceId", desc: "The source to watch (a property id names its built-in default source)."},
			{tf: "key_id", api: "keyId", desc: "The API key to watch."},
			{tf: "property_id", api: "propertyId", desc: "Only events of this property (event and source targets)."},
			{tf: "source", api: "source", kind: kJSON, desc: "report_value or audience_size: JSON (use jsonencode) {kind = \"report\", reportId, value = \"total\"|\"conversion\"|\"uniques\"|\"revenue\"|\"size\"} or {kind = \"audience\", audienceId}."},
			{tf: "rule", api: "rule", def: "both", desc: "drop_to_zero, drop, spike, both (default), any (zero, drop or spike) or silent. silent needs source_id or key_id and silent_minutes."},
			{tf: "drop_factor", api: "dropFactor", kind: kNumber, desc: "Rules drop and any: fire when the value is this share below the baseline (0.4 = 40%; above 0 and below 1; default 0.4)."},
			{tf: "baseline", api: "baseline", def: "mean_7d", desc: "mean_7d (the mean of the same-sized windows of the previous 7 days) or same_hour_weekday (the same window on the same weekday over the previous 4 weeks)."},
			{tf: "filters", api: "filters", kind: kJSON, desc: "event_volume with an event target: JSON list (use jsonencode) of up to 10 analytics query filters, e.g. [{dim = \"country\", op = \"eq\", value = \"DE\"}]."},
			{tf: "notify_recovery", api: "notifyRecovery", kind: kBool, def: true, desc: "Send a message when the monitor returns to normal after zero, drop or spike."},
			{tf: "factor", api: "factor", kind: kNumber, def: 2.0, desc: "Spike multiple of the usual volume (1.1 to 100)."},
			{tf: "window_minutes", api: "windowMinutes", kind: kNumber, def: 60.0, desc: "Window of the rules, in minutes (5 to 1440 for an event, up to 10080 for a report or audience; steps of 5); compared with the baseline."},
			{tf: "min_baseline", api: "minBaseline", kind: kNumber, def: 5.0, desc: "A usual volume under this is too quiet to judge."},
			{tf: "silent_minutes", api: "silentMinutes", kind: kNumber, desc: "Rule silent: alert when the target has had no event for this many minutes (5 to 1440)."},
			{tf: "active_hours", api: "activeHours", kind: kJSON, desc: "JSON {\"fromHour\": 8, \"toHour\": 18} (UTC hours; from above to wraps midnight). The monitor, whatever it measures, is only checked inside them."},
			{tf: "channels", api: "channels", kind: kJSON, required: true, desc: "JSON list (use jsonencode) of {kind = \"email\", to} or {kind = \"webhook\", url} (public https)."},
			{tf: "paused", api: "paused", kind: kBool, def: false, desc: "Stops checks and alerts while true."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			row, err := c.findIn(ctx, "analytics/monitors", nil, "id", sv(v, "$id"))
			if row == nil || err != nil {
				return row, err
			}
			// the target is one object in the API and three attributes here
			if t, ok := row["target"].(map[string]any); ok {
				if x, ok := t["sourceId"]; ok {
					row["sourceId"] = x
				}
				if x, ok := t["keyId"]; ok {
					row["keyId"] = x
				}
			}
			if row["event"] == "" {
				delete(row, "event")
			}
			return row, nil
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			var out vals
			if prior == nil {
				if err := c.Do(ctx, http.MethodPost, "analytics/monitors", nil, monitorBody(c, v, nil), &out); err != nil {
					return nil, err
				}
				if p, _ := v["paused"].(bool); p { // create takes no paused
					err := c.Do(ctx, http.MethodPatch, "analytics/monitors/"+sv(out, "id"), nil, vals{"orgId": c.Org, "paused": true}, &out)
					return out, err
				}
				return out, nil
			}
			err := c.Do(ctx, http.MethodPatch, "analytics/monitors/"+sv(v, "$id"), nil, monitorBody(c, v, prior), &out)
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "analytics/monitors/"+sv(v, "$id"), nil, nil, nil)
		},
	}
}

// newAnalyticsMonitorResource keeps `bivrotha_analytics_monitor` working: the same resource as
// bivrotha_monitor under its earlier name.
func newAnalyticsMonitorResource() resource.Resource {
	r := newMonitorResource().(*docResource)
	r.typ = "analytics_monitor"
	r.deprecated = "bivrotha_analytics_monitor is renamed bivrotha_monitor; the two behave alike. Move the resource with a `moved` block."
	return r
}
