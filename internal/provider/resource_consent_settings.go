package provider

import (
	"context"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// builtinSignalRemoves is what GPC and DNT remove when a row names no list (CS-6).
var builtinSignalRemoves = []string{"advertising", "clean_room", "research"}

// signalList is a list of purposes as the API answers it: lower case, no repeats, sorted. ok is false
// for the built-in three, which a row leaves out (so a config that never heard of the keys reads back equal).
func signalList(v any) (list []string, ok bool) {
	xs, isList := v.([]any)
	if !isList {
		return nil, false
	}
	seen := map[string]bool{}
	list = []string{}
	for _, x := range xs {
		p := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(sv(vals{"p": x}, "p"))), "purpose_")
		if p != "" && !seen[p] {
			seen[p] = true
			list = append(list, p)
		}
	}
	sort.Strings(list)
	return list, strings.Join(list, ",") != strings.Join(builtinSignalRemoves, ",")
}

// purposeBasis reads a row's purposeBasis (CS-2) in the form the API answers: short lower-case purpose
// names mapped to legitimate_interest or contract. consent is the default and is dropped, so a config
// that never named a basis reads back equal.
func purposeBasis(v any) map[string]string {
	out := map[string]string{}
	m, _ := v.(map[string]any)
	for k, b := range m {
		basis := sv(vals{"b": b}, "b")
		if basis == "consent" || basis == "" {
			continue
		}
		out[strings.TrimPrefix(strings.ToLower(strings.TrimSpace(k)), "purpose_")] = basis
	}
	return out
}

// consentRegions keeps one property's rows in the API's input shape, sorted by region, so state compares stably.
// gpcRemoves and dntRemoves are kept only where they differ from the built-in three.
func consentRegions(rows []any, propertyID string) []any {
	out := []any{}
	for _, r := range rows {
		m, ok := r.(map[string]any)
		if !ok || sv(m, "propertyId") != propertyID {
			continue
		}
		row := map[string]any{
			"region": strings.ToUpper(sv(m, "region")), "mode": m["mode"], "defaultPurposes": m["defaultPurposes"],
			"honorGpc": m["honorGpc"], "honorDnt": m["honorDnt"], "verifyConsentRef": m["verifyConsentRef"], "maxAgeDays": m["maxAgeDays"],
		}
		for _, k := range []string{"gpcRemoves", "dntRemoves"} {
			if l, own := signalList(m[k]); own {
				row[k] = l
			}
		}
		// a row that runs no purpose on another basis reads back without the key (CS-2)
		if b := purposeBasis(m["purposeBasis"]); len(b) > 0 {
			row["purposeBasis"] = b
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

// consentNotices keeps the property's notice versions in the API's input shape, sorted by effective
// time then version, so state compares stably (CS-18).
func consentNotices(rows []any) []any {
	out := []any{}
	for _, r := range rows {
		m, ok := r.(map[string]any)
		if !ok {
			continue
		}
		out = append(out, map[string]any{
			"version": m["version"], "effectiveAt": m["effectiveAt"], "material": m["material"],
			"graceDays": m["graceDays"], "textHash": m["textHash"],
		})
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i].(map[string]any), out[j].(map[string]any)
		if sv(a, "effectiveAt") != sv(b, "effectiveAt") {
			return sv(a, "effectiveAt") < sv(b, "effectiveAt")
		}
		return sv(a, "version") < sv(b, "version")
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
	put := func(ctx context.Context, c *Client, pid string, regions, notices any, withdrawal, onRevoke string, acknowledge any) error {
		body := vals{
			"orgId": c.Org, "propertyId": pid, "regions": regions,
			"cmpWithdrawal": withdrawal, "onRevoke": onRevoke,
		}
		if acknowledge != nil {
			body["acknowledge"] = acknowledge // CS-6: a US row below the built-in three needs it
		}
		if notices != nil { // omitted keeps the live list; [] removes it
			body["notices"] = notices
		}
		return c.Do(ctx, http.MethodPut, "consent/settings", nil, body, nil)
	}
	return &docResource{
		typ:  "consent_settings",
		desc: "Consent settings of one property (CON-2, CON-12, CS-30, CS-37): the whole region set, what a full withdrawal relayed by the consent platform does, and what a revoke does to stored events. Destroy clears the property's overrides so the org-wide rows apply, and resets both options to their defaults. Sensitive under an approval policy: prefer `bivrotha apply`, or set the provider's approval_id.",
		fields: []field{
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property id."},
			{tf: "regions", api: "regions", kind: kJSON, required: true, desc: "JSON list of {region, mode (opt_in|opt_out), defaultPurposes, honorGpc, honorDnt, gpcRemoves, dntRemoves, purposeBasis, verifyConsentRef, maxAgeDays, ageOfConsent}; give every field so it reads back equal. maxAgeDays (1 to 3650, or null) is how many days an answer given under the row counts (CS-19). ageOfConsent (12 to 18, or null for the built-in table) is the age below which a parental receipt is needed (CS-62). gpcRemoves and dntRemoves list the purposes a GPC or DNT signal removes: leave them out for the built-in three (advertising, clean_room, research), and never list the built-in three explicitly or the plan keeps showing a difference. security is refused. purposeBasis (CS-2) is an object of purpose to legitimate_interest or contract, for analytics, personalization, recommendations and measurement only: an event for such a purpose is kept with no receipt unless the person denied it. Leave it out for consent everywhere; advertising, research, clean_room and messaging are refused (422 basis_requires_consent). You, as controller, own the lawful-basis assessment."},
			{tf: "acknowledge", api: "acknowledge", kind: kStrings, writeOnly: true, desc: "Guard rails you accept, for example [\"gpc_below_required\"]: needed to save a row for the US, a US subdivision or a group with US subdivisions that honours GPC for fewer purposes than the built-in three. Sent with every write; not read back."},
			{tf: "notices", api: "notices", kind: kJSON, desc: "JSON list of the property's consent notice versions {version, effectiveAt, material, graceDays, textHash} (CS-18); give every field so it reads back equal. A material version asks everyone who answered under an older notice again once its graceDays are over; check the effect first with `bivrotha consent-settings notices impact`. A property that lists any version uses its list instead of the org's. Omit to leave the live list alone; [] removes it."},
			{tf: "cmp_withdrawal", api: "cmpWithdrawal", def: "revoke", desc: "What a full withdrawal relayed by the consent platform does: revoke (default; withdraws consent and what was derived from it) or erase (also tombstones the person and deletes the raw events). A change that denies only some purposes never erases."},
			{tf: "version", api: "version", computed: true, desc: "The version of the property's region policies after the last change (CS-9): GET /consent/settings/versions lists them, and POST /consent/settings/versions/{n}/activate restores one."},
			{tf: "on_revoke", api: "onRevoke", def: "keep", desc: "What a revoke that does not erase does to the raw events already stored: keep (default; until retention), strip_purpose (remove the revoked purposes from each event) or delete_if_no_purpose_left (also delete, permanently, events left with no purpose)."},
		},
		id:     func(v vals) string { return sv(v, "propertyId") },
		fromID: func(id string) vals { return vals{"propertyId": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r struct {
				Regions       []any  `json:"regions"`
				Notices       []any  `json:"notices"`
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
			notices := consentNotices(r.Notices)
			if len(regions) == 0 && len(notices) == 0 && withdrawal == "revoke" && onRevoke == "keep" {
				return nil, nil
			}
			out := vals{
				"propertyId": pid, "regions": regions,
				"cmpWithdrawal": withdrawal, "onRevoke": onRevoke, "version": strconv.Itoa(r.Version),
			}
			if _, managed := v["notices"]; managed || len(notices) > 0 {
				out["notices"] = notices
			}
			return out, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			return nil, put(ctx, c, sv(v, "propertyId"), v["regions"], v["notices"],
				orDefault(sv(v, "cmpWithdrawal"), "revoke"), orDefault(sv(v, "onRevoke"), "keep"), v["acknowledge"])
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return put(ctx, c, sv(v, "propertyId"), []any{}, []any{}, "revoke", "keep", nil)
		},
	}
}
