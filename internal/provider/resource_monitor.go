package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// monitorBody is the request body of a monitor: the target comes from whichever of event, source_id and
// key_id is set, and a removed property or active_hours is sent as null (the API keeps omitted fields).
func monitorBody(c *Client, v vals, prior vals) vals {
	body := vals{"orgId": c.Org, "name": v["name"], "rule": v["rule"], "factor": v["factor"],
		"windowMinutes": v["windowMinutes"], "minBaseline": v["minBaseline"], "channels": v["channels"]}
	switch {
	case v["sourceId"] != nil:
		body["target"] = vals{"type": "source", "sourceId": v["sourceId"]}
	case v["keyId"] != nil:
		body["target"] = vals{"type": "key", "keyId": v["keyId"]}
	default:
		body["target"] = vals{"type": "event", "event": v["event"]}
	}
	for _, k := range []string{"propertyId", "silentMinutes", "activeHours"} {
		if v[k] != nil {
			body[k] = v[k]
		} else if prior != nil && prior[k] != nil {
			body[k] = nil
		}
	}
	return body
}

func newMonitorResource() resource.Resource {
	return &docResource{
		typ: "monitor",
		desc: "A volume monitor (OP-85): alerts when an event, a source or an API key drops to zero, spikes, or goes silent " +
			"(no event for silent_minutes). Watch exactly one of event, source_id and key_id. Windows start at 5 minutes; " +
			"monitors on a source or key and silent monitors are checked every minute. Destroy deletes the monitor and its alert history.",
		fields: []field{
			{tf: "name", api: "name", required: true, desc: "Monitor name (up to 120 characters)."},
			{tf: "event", api: "event", desc: "The event name to watch. Set exactly one of event, source_id and key_id."},
			{tf: "source_id", api: "sourceId", desc: "The source to watch (a property id names its built-in default source)."},
			{tf: "key_id", api: "keyId", desc: "The API key to watch."},
			{tf: "property_id", api: "propertyId", desc: "Only events of this property (event and source targets)."},
			{tf: "rule", api: "rule", def: "both", desc: "drop_to_zero, spike, both (default) or silent. silent needs source_id or key_id and silent_minutes."},
			{tf: "factor", api: "factor", kind: kNumber, def: 2.0, desc: "Spike multiple of the usual volume (1.1 to 100)."},
			{tf: "window_minutes", api: "windowMinutes", kind: kNumber, def: 60.0, desc: "Window of drop_to_zero, spike and both, in minutes (5 to 1440, steps of 5); compared with the same window over the previous 7 days."},
			{tf: "min_baseline", api: "minBaseline", kind: kNumber, def: 5.0, desc: "A usual volume under this is too quiet to judge."},
			{tf: "silent_minutes", api: "silentMinutes", kind: kNumber, desc: "Rule silent: alert when the target has had no event for this many minutes (5 to 1440)."},
			{tf: "active_hours", api: "activeHours", kind: kJSON, desc: "Rule silent: JSON {\"fromHour\": 8, \"toHour\": 18} (UTC hours; from above to wraps midnight). The monitor is only checked inside them."},
			{tf: "channels", api: "channels", kind: kJSON, required: true, desc: "JSON list (use jsonencode) of {kind = \"email\", to} or {kind = \"webhook\", url} (public https)."},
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
				err := c.Do(ctx, http.MethodPost, "analytics/monitors", nil, monitorBody(c, v, nil), &out)
				return out, err
			}
			err := c.Do(ctx, http.MethodPatch, "analytics/monitors/"+sv(v, "$id"), nil, monitorBody(c, v, prior), &out)
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "analytics/monitors/"+sv(v, "$id"), nil, nil, nil)
		},
	}
}
