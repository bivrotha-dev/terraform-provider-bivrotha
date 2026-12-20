package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// analyticsSettingsRow reads the org's analytics zone and week start. The group floor (group_min_cohort)
// shares the API row but is not managed here, so changing it elsewhere does not show as drift.
func analyticsSettingsRow(ctx context.Context, c *Client, _ vals) (vals, error) {
	var out struct {
		Tz        string `json:"tz"`
		WeekStart string `json:"weekStart"`
	}
	if err := c.Do(ctx, http.MethodGet, "analytics/settings", nil, nil, &out); err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return vals{"tz": out.Tz, "weekStart": out.WeekStart}, nil
}

// analyticsSettingsBody is the PUT body: the configuration is the whole truth, so an argument left out is
// the default (UTC, monday), not "keep what is there".
func analyticsSettingsBody(v vals) vals {
	tz, ws := v["tz"], v["weekStart"]
	if tz == nil || tz == "" {
		tz = "UTC"
	}
	if ws == nil || ws == "" {
		ws = "monday"
	}
	return vals{"tz": tz, "weekStart": ws}
}

func newAnalyticsSettingsResource() resource.Resource {
	return &docResource{
		typ: "analytics_settings",
		desc: "The org's analytics time zone and week start (AJ-89). tz is the IANA zone days, weeks and months are cut in " +
			"when a request names none and is not about one property that has its own zone (a date-only from and to are " +
			"that zone's midnight); week_start is the first day of weekly buckets. There is one per org; destroy sets " +
			"UTC and monday again. The smallest group cohort of the same API row is not managed here. Needs org.manage.",
		fields: []field{
			{tf: "tz", api: "tz", def: "UTC", desc: "IANA time zone, for example America/New_York."},
			{tf: "week_start", api: "weekStart", def: "monday", desc: "First day of the week: monday or sunday."},
		},
		id:     func(vals) string { return "analytics_settings" },
		fromID: func(string) vals { return vals{} },
		read:   analyticsSettingsRow,
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			if err := c.Do(ctx, http.MethodPut, "analytics/settings", nil, analyticsSettingsBody(v), nil); err != nil {
				return nil, err
			}
			return analyticsSettingsRow(ctx, c, v)
		},
		del: func(ctx context.Context, c *Client, _ vals) error {
			return c.Do(ctx, http.MethodPut, "analytics/settings", nil, analyticsSettingsBody(vals{}), nil)
		},
	}
}
