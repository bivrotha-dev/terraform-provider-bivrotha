package provider

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newJourneySettingsResource() resource.Resource {
	return &docResource{
		typ:  "journey_settings",
		desc: "The org-wide journey settings (JRN-3, MK-70): the most messages one person gets across every journey in a window, and the switch for event-entry journeys. One per org. Destroy removes the cap and turns event journeys on.",
		fields: []field{
			{tf: "frequency_cap_max", api: "frequencyCapMax", kind: kNumber, desc: "Most messages one person gets in the window; unset (with the window) = no cap."},
			{tf: "frequency_cap_per_secs", api: "frequencyCapPerSecs", kind: kNumber, desc: "The window, in seconds."},
			{tf: "journey_events", api: "journeyEvents", kind: kBool, def: true, desc: "`false` stops event-entry journeys, wait_event releases and exit_on for the org."},
		},
		id:     func(vals) string { return "default" },
		fromID: func(string) vals { return vals{} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r vals
			if err := c.Do(ctx, http.MethodGet, "journeys/settings", nil, nil, &r); err != nil {
				return nil, err
			}
			if cap, ok := r["frequencyCap"].(map[string]any); ok {
				r["frequencyCapMax"] = cap["max"]
				if r["frequencyCapPerSecs"] = cap["perSecs"]; cap["perSecs"] == nil {
					r["frequencyCapPerSecs"] = cap["per_secs"]
				}
			}
			return r, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			var cap any
			if v["frequencyCapMax"] != nil || v["frequencyCapPerSecs"] != nil {
				if v["frequencyCapMax"] == nil || v["frequencyCapPerSecs"] == nil {
					return nil, fmt.Errorf("frequency_cap_max and frequency_cap_per_secs are set together")
				}
				cap = vals{"max": v["frequencyCapMax"], "perSecs": v["frequencyCapPerSecs"]}
			}
			body := vals{"orgId": c.Org, "frequencyCap": cap}
			if v["journeyEvents"] != nil {
				body["journeyEvents"] = v["journeyEvents"]
			}
			return nil, c.Do(ctx, http.MethodPut, "journeys/settings", nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodPut, "journeys/settings", nil, vals{"orgId": c.Org, "frequencyCap": nil, "journeyEvents": true}, nil)
		},
	}
}
