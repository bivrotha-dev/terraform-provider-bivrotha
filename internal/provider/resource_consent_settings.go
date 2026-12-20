package provider

import (
	"context"
	"net/http"
	"sort"
	"strconv"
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
		row := map[string]any{
			"region": strings.ToUpper(sv(m, "region")), "mode": m["mode"], "defaultPurposes": m["defaultPurposes"],
			"honorGpc": m["honorGpc"], "honorDnt": m["honorDnt"], "verifyConsentRef": m["verifyConsentRef"],
		}
		// a row with no age of its own reads back without the key, so existing configs stay equal (CS-62)
		if m["ageOfConsent"] != nil {
			row["ageOfConsent"] = m["ageOfConsent"]
		}
		out = append(out, row)
	}
	sort.Slice(out, func(i, j int) bool {
		return sv(out[i].(map[string]any), "region") < sv(out[j].(map[string]any), "region")
	})
	return out
}

func orDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

func newConsentSettingsResource() resource.Resource {
	put := func(ctx context.Context, c *Client, pid string, regions any, withdrawal, onRevoke string) error {
		return c.Do(ctx, http.MethodPut, "consent/settings", nil, vals{
			"orgId": c.Org, "propertyId": pid, "regions": regions,
			"cmpWithdrawal": withdrawal, "onRevoke": onRevoke,
		}, nil)
	}
	return &docResource{
		typ:  "consent_settings",
		desc: "Consent settings of one property (CON-2, CON-12, CS-30, CS-37): the whole region set, what a full withdrawal relayed by the consent platform does, and what a revoke does to stored events. Destroy clears the property's overrides so the org-wide rows apply, and resets both options to their defaults. Sensitive under an approval policy: prefer `bivrotha apply`, or set the provider's approval_id.",
		fields: []field{
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property id."},
			{tf: "regions", api: "regions", kind: kJSON, required: true, desc: "JSON list of {region, mode (opt_in|opt_out), defaultPurposes, honorGpc, honorDnt, verifyConsentRef, ageOfConsent (12 to 18, or null for the built-in table)}; give every field so it reads back equal."},
			{tf: "cmp_withdrawal", api: "cmpWithdrawal", def: "revoke", desc: "What a full withdrawal relayed by the consent platform does: revoke (default; withdraws consent and what was derived from it) or erase (also tombstones the person and deletes the raw events). A change that denies only some purposes never erases."},
			{tf: "version", api: "version", computed: true, desc: "The version of the property's region policies after the last change (CS-9): GET /consent/settings/versions lists them, and POST /consent/settings/versions/{n}/activate restores one."},
			{tf: "on_revoke", api: "onRevoke", def: "keep", desc: "What a revoke that does not erase does to the raw events already stored: keep (default; until retention), strip_purpose (remove the revoked purposes from each event) or delete_if_no_purpose_left (also delete, permanently, events left with no purpose)."},
		},
		id:     func(v vals) string { return sv(v, "propertyId") },
		fromID: func(id string) vals { return vals{"propertyId": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r struct {
				Regions       []any  `json:"regions"`
				CMPWithdrawal string `json:"cmpWithdrawal"`
				OnRevoke      string `json:"onRevoke"`
				Version       int    `json:"version"`
			}
			pid := sv(v, "propertyId")
			if err := c.Do(ctx, http.MethodGet, "consent/settings", q("propertyId", pid), nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			regions := consentRegions(r.Regions, pid)
			withdrawal, onRevoke := orDefault(r.CMPWithdrawal, "revoke"), orDefault(r.OnRevoke, "keep")
			// Gone only when nothing is managed: no regions and both options at their defaults.
			if len(regions) == 0 && withdrawal == "revoke" && onRevoke == "keep" {
				return nil, nil
			}
			return vals{
				"propertyId": pid, "regions": regions,
				"cmpWithdrawal": withdrawal, "onRevoke": onRevoke, "version": strconv.Itoa(r.Version),
			}, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			return nil, put(ctx, c, sv(v, "propertyId"), v["regions"],
				orDefault(sv(v, "cmpWithdrawal"), "revoke"), orDefault(sv(v, "onRevoke"), "keep"))
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return put(ctx, c, sv(v, "propertyId"), []any{}, "revoke", "keep")
		},
	}
}
