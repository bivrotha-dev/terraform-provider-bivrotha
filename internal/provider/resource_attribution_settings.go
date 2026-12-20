package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// defaultCodeParams are the names a referral code is read from until the org sets its own.
var defaultCodeParams = []any{"ref", "referral_code", "partner", "via"}

// attributionSettingsRow reads the org's channel rules and code parameters.
func attributionSettingsRow(ctx context.Context, c *Client, _ vals) (vals, error) {
	var out struct {
		ChannelRules []any `json:"channelRules"`
		CodeParams   []any `json:"codeParams"`
	}
	if err := c.Do(ctx, http.MethodGet, "analytics/attribution/settings", nil, nil, &out); err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if out.ChannelRules == nil {
		out.ChannelRules = []any{}
	}
	return vals{"channelRules": out.ChannelRules, "codeParams": out.CodeParams}, nil
}

// attributionSettingsBody is the PUT body: the configuration is the whole truth, so an argument left
// out is the default (no rules, the default code parameters), not "keep what is there".
func attributionSettingsBody(v vals) vals {
	rules, params := v["channelRules"], v["codeParams"]
	if rules == nil {
		rules = []any{}
	}
	if l, ok := params.([]any); params == nil || (ok && len(l) == 0) {
		params = defaultCodeParams
	}
	return vals{"channelRules": rules, "codeParams": params}
}

func newAttributionSettingsResource() resource.Resource {
	return &docResource{
		typ: "attribution_settings",
		desc: "How the org groups touches into channels and which parameters carry a referral code (AJ-98). " +
			"channel_rules is an ordered JSON list (use jsonencode), first match wins: " +
			"[{channel, when: {source?, medium?, referrerHost? (suffix match), code? (\"any\" or a list)}}], at most 50. " +
			"Rules apply when a report is read, so an edit changes history. code_params are the URL parameters and event " +
			"attributes a referral code is read from, in order (default ref, referral_code, partner, via). " +
			"There is one per org; destroy removes the rules and restores the default parameters. Needs property.manage.",
		fields: []field{
			{tf: "channel_rules", api: "channelRules", kind: kJSON, desc: "JSON list (use jsonencode) of {channel, when: {source, medium, referrerHost, code}}; first match wins."},
			{tf: "code_params", api: "codeParams", kind: kStrings, desc: "Names a referral code is read from, in order; 1-10. Default ref, referral_code, partner, via."},
		},
		id:     func(vals) string { return "attribution_settings" },
		fromID: func(string) vals { return vals{} },
		read:   attributionSettingsRow,
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			if err := c.Do(ctx, http.MethodPut, "analytics/attribution/settings", nil, attributionSettingsBody(v), nil); err != nil {
				return nil, err
			}
			return attributionSettingsRow(ctx, c, v)
		},
		del: func(ctx context.Context, c *Client, _ vals) error {
			return c.Do(ctx, http.MethodPut, "analytics/attribution/settings", nil, attributionSettingsBody(vals{}), nil)
		},
	}
}
