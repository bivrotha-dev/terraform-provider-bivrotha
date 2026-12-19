package provider

import (
	"context"
	"net/http"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// consentRegions keeps one property's rows in the API's input shape, sorted by region, so state compares stably.
func consentRegions(rows []any, propertyID string) []any {
	out := []any{}
	for _, r := range rows {
		m, ok := r.(map[string]any)
		if !ok || sv(m, "propertyId") != propertyID {
			continue
		}
		out = append(out, map[string]any{
			"region": strings.ToUpper(sv(m, "region")), "mode": m["mode"], "defaultPurposes": m["defaultPurposes"],
			"honorGpc": m["honorGpc"], "honorDnt": m["honorDnt"], "verifyConsentRef": m["verifyConsentRef"],
		})
	}
	sort.Slice(out, func(i, j int) bool {
		return sv(out[i].(map[string]any), "region") < sv(out[j].(map[string]any), "region")
	})
	return out
}

func newConsentSettingsResource() resource.Resource {
	put := func(ctx context.Context, c *Client, pid string, regions any) error {
		return c.Do(ctx, http.MethodPut, "consent/settings", nil, vals{"orgId": c.Org, "propertyId": pid, "regions": regions}, nil)
	}
	return &docResource{
		typ:  "consent_settings",
		desc: "Consent jurisdiction defaults of one property (CON-2, CON-12): the whole region set. Destroy clears the property's overrides so the org-wide rows apply. Sensitive under an approval policy: prefer `bivrotha apply`, or set the provider's approval_id.",
		fields: []field{
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property id."},
			{tf: "regions", api: "regions", kind: kJSON, required: true, desc: "JSON list of {region, mode (opt_in|opt_out), defaultPurposes, honorGpc, honorDnt, verifyConsentRef}; give every field so it reads back equal."},
		},
		id:     func(v vals) string { return sv(v, "propertyId") },
		fromID: func(id string) vals { return vals{"propertyId": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r struct {
				Regions []any `json:"regions"`
			}
			pid := sv(v, "propertyId")
			if err := c.Do(ctx, http.MethodGet, "consent/settings", q("propertyId", pid), nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			regions := consentRegions(r.Regions, pid)
			if len(regions) == 0 {
				return nil, nil
			}
			return vals{"propertyId": pid, "regions": regions}, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			return nil, put(ctx, c, sv(v, "propertyId"), v["regions"])
		},
		del: func(ctx context.Context, c *Client, v vals) error { return put(ctx, c, sv(v, "propertyId"), []any{}) },
	}
}
