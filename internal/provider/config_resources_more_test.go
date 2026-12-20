package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestConsentRegionsKeepsOnePropertySorted(t *testing.T) {
	rows := []any{
		map[string]any{"propertyId": nil, "region": "*", "mode": "opt_out"},
		map[string]any{"propertyId": "p", "region": "uk", "mode": "opt_in", "honorGpc": true, "updatedAt": "t"},
		map[string]any{"propertyId": "p", "region": "EU", "mode": "opt_in"},
	}
	got := consentRegions(rows, "p")
	if len(got) != 2 || got[0].(map[string]any)["region"] != "EU" || got[1].(map[string]any)["region"] != "UK" {
		t.Fatalf("got %v", got)
	}
	if _, ok := got[1].(map[string]any)["updatedAt"]; ok {
		t.Fatal("server fields must not reach state")
	}
}

func TestWithoutDropsKeysIdAndNils(t *testing.T) {
	got := without(vals{"$id": "x", "a": 1, "b": nil, "propertyId": "p"}, "propertyId")
	if !reflect.DeepEqual(got, vals{"a": 1}) {
		t.Fatalf("got %v", got)
	}
}

func TestNewConfigResourcesAreRegistered(t *testing.T) {
	names := map[string]bool{}
	for _, f := range (&bivrothaProvider{}).Resources(context.Background()) {
		if d, ok := f().(*docResource); ok {
			names[d.typ] = true
		}
	}
	for _, n := range []string{"experiment", "catalog", "warehouse_connection", "consent_settings",
		"sdk_config", "event_policy", "schema_settings", "member_policy", "preference_centre", "network_controls", "profile_panel"} {
		if !names[n] {
			t.Errorf("%s not registered", n)
		}
	}
}

func TestCFG6ResourcesAndDataSourcesAreRegistered(t *testing.T) {
	names := map[string]bool{}
	for _, f := range (&bivrothaProvider{}).Resources(context.Background()) {
		if d, ok := f().(*docResource); ok {
			names[d.typ] = true
		}
	}
	for _, n := range []string{"recommendation_slot", "catalog_feed", "computed_trait", "warehouse_export", "preference_definition"} {
		if !names[n] {
			t.Errorf("%s not registered", n)
		}
	}
	if n := len((&bivrothaProvider{}).DataSources(context.Background())); n < 10 {
		t.Errorf("want >= 10 data sources, got %d", n)
	}
}

func TestRowsInTakesArrayOrWrapper(t *testing.T) {
	if len(rowsIn([]any{1, 2}, "items")) != 2 || len(rowsIn(map[string]any{"purposes": []any{1}}, "purposes")) != 1 {
		t.Fatal("rowsIn")
	}
	if got := rowsIn(map[string]any{"x": 1}, "items"); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}

func TestClientSendsApprovalOnWrites(t *testing.T) {
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Method+"="+r.Header.Get("x-config-approval"))
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, ApprovalID: "ap1"}
	_ = c.Do(context.Background(), http.MethodGet, "x", nil, nil, nil)
	_ = c.Do(context.Background(), http.MethodPut, "x", nil, vals{}, nil)
	if !reflect.DeepEqual(got, []string{"GET=", "PUT=ap1"}) {
		t.Fatalf("got %v", got)
	}
}

func TestPickPrefersNewEnvNames(t *testing.T) {
	t.Setenv("BIVROTHA_ORG", "")
	t.Setenv("NET_ORG", "old")
	if pick(types.StringNull(), "BIVROTHA_ORG", "NET_ORG") != "old" {
		t.Fatal("fallback")
	}
	t.Setenv("BIVROTHA_ORG", "new")
	if pick(types.StringNull(), "BIVROTHA_ORG", "NET_ORG") != "new" {
		t.Fatal("new name first")
	}
}

func TestSchemaSettingsRowPicksTheEvent(t *testing.T) {
	rows := []map[string]any{
		{"eventName": "a", "compatibility": "none", "sensitive": map[string]any{}},
		{"eventName": "purchase", "compatibility": "minor",
			"sensitive":     map[string]any{"email": []any{"support"}},
			"subjectMatter": map[string]any{"title": "item"}, "uniqueBy": []any{"order_id"}},
		{"eventName": "refund", "compatibility": "major", "uniqueBy": []any{}},
	}
	got := schemaSettingsRow(rows, "purchase")
	if got["compatibility"] != "minor" || got["eventName"] != "purchase" {
		t.Fatalf("got %v", got)
	}
	if m, ok := got["subjectMatter"].(map[string]any); !ok || m["title"] != "item" {
		t.Fatalf("the item fields are read back: %v", got)
	}
	if u, _ := got["uniqueBy"].([]any); len(u) != 1 || u[0] != "order_id" {
		t.Fatalf("unique_by lost: %v", got)
	}
	if _, set := schemaSettingsRow(rows, "refund")["uniqueBy"]; set {
		t.Fatal("an empty uniqueBy reads as unset")
	}
	if schemaSettingsRow(rows, "missing") != nil {
		t.Fatal("an event never saved has no state")
	}
}

// EV-57: a property's row is told apart from the org's, and the id says which.
func TestSchemaSettingsRowsPerProperty(t *testing.T) {
	const p = "0190a0a0-0000-7000-8000-000000000001"
	rows := []map[string]any{
		{"eventName": "purchase", "propertyId": nil, "compatibility": "minor", "sensitive": map[string]any{}},
		{"eventName": "purchase", "propertyId": p, "compatibility": "none", "sensitive": map[string]any{}},
	}
	if got := schemaSettingsRowFor(rows, "purchase", p); got["compatibility"] != "none" || got["propertyId"] != p {
		t.Fatalf("property row: %v", got)
	}
	if got := schemaSettingsRowFor(rows, "purchase", ""); got["compatibility"] != "minor" || got["propertyId"] != nil {
		t.Fatalf("org row: %v", got)
	}
	// the API answers a property's read with the org's row when it saved none: not this resource's
	if schemaSettingsRowFor(rows[:1], "purchase", p) != nil {
		t.Fatal("an event the property never saved has no state of its own")
	}
	if scopedID("", "purchase") != "purchase" || scopedID(p, "purchase") != p+"/purchase" {
		t.Fatal("scopedID")
	}
	if pp, n := splitScopedID(p + "/purchase"); pp != p || n != "purchase" {
		t.Fatalf("split: %q %q", pp, n)
	}
	if pp, n := splitScopedID("purchase"); pp != "" || n != "purchase" {
		t.Fatalf("split org: %q %q", pp, n)
	}
}

// EV-58: the unknown-event and unregistered-field rules are optional (unset follows schema_mode).
func TestEventPolicyHasClassRules(t *testing.T) {
	r := newEventPolicyResource().(*docResource)
	seen := map[string]bool{}
	for _, f := range r.fields {
		seen[f.tf] = f.def == nil && !f.required
	}
	for _, k := range []string{"unknown_events", "unregistered_fields"} {
		if !seen[k] {
			t.Errorf("%s must be an optional field without a default", k)
		}
	}
}

// RC-45: only the catalog forces a new feed; every other setting is a PATCH that keeps the id and the hook token.
func TestCatalogFeedChangesUpdateInPlace(t *testing.T) {
	r := newCatalogFeedResource().(*docResource)
	for _, f := range r.fields {
		if f.replace != (f.tf == "catalog") {
			t.Errorf("%s: replace=%v, only catalog may force replacement", f.tf, f.replace)
		}
		if f.tf == "hook_token" && (!f.sensitive || !f.computed) {
			t.Errorf("hook_token must be computed and sensitive")
		}
	}
	c, got := stubAPI(t, map[string]string{
		"POST /api/v1/catalogs/feeds":  `{"id":"f1","catalog":"shop","everyMinutes":60,"hookToken":"bvfeed_abc"}`,
		"PATCH /api/v1/catalogs/feeds": `{"id":"f1","catalog":"shop","everyMinutes":5}`,
	})
	ctx := context.Background()
	v := vals{"catalog": "shop", "url": "https://h.test/f.json", "format": "json", "everyMinutes": 60.0}
	row, err := r.write(ctx, c, v, nil)
	if err != nil || row["hookToken"] != "bvfeed_abc" {
		t.Fatalf("create %v %v", row, err)
	}
	// interval change: one PATCH of the settings, no DELETE, the token is carried over from the state
	next := vals{"$id": "f1", "catalog": "shop", "url": "https://h.test/f.json", "format": "json", "everyMinutes": 5.0}
	prior := vals{"$id": "f1", "hookToken": "bvfeed_abc", "fieldMap": map[string]any{"owner": "seller"}}
	row, err = r.write(ctx, c, next, prior)
	if err != nil || row["id"] != "f1" || row["hookToken"] != "bvfeed_abc" {
		t.Fatalf("update %v %v", row, err)
	}
	last := (*got)[len(*got)-1]
	body, _ := last.body.(map[string]any)
	if last.method != "PATCH" || body["everyMinutes"] != 5.0 || body["catalog"] != nil || body["hookToken"] != nil {
		t.Fatalf("patch %v", last)
	}
	// a mapping removed from the config is cleared, not left behind
	if m, ok := body["fieldMap"].(map[string]any); !ok || len(m) != 0 {
		t.Fatalf("fieldMap should be cleared: %v", body)
	}
	for _, c := range *got {
		if c.method == "DELETE" {
			t.Fatalf("an in-place update must not delete the feed: %v", *got)
		}
	}
}

// MK-40: the catalog's vector declaration is sent as given, and the coverage count the API adds is not config.
func TestCatalogVectorDeclaration(t *testing.T) {
	r := newCatalogResource().(*docResource)
	c, got := stubAPI(t, map[string]string{
		"PUT /api/v1/catalogs": `{}`,
		"GET /api/v1/catalogs": `[{"name":"shop","description":"","vector":{"name":"emb","dimensions":8,"metric":"cosine","coverage":{"withVector":3,"items":5}}}]`,
	})
	ctx := context.Background()
	decl := map[string]any{"name": "emb", "dimensions": 8.0, "metric": "cosine"}
	if _, err := r.write(ctx, c, vals{"name": "shop", "vector": decl}, nil); err != nil {
		t.Fatal(err)
	}
	body, _ := (*got)[0].body.(map[string]any)
	if v, _ := body["vector"].(map[string]any); v["dimensions"] != 8.0 || v["metric"] != "cosine" {
		t.Fatalf("PUT body %v", body)
	}
	row, err := r.read(ctx, c, vals{"name": "shop"})
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := row["vector"].(map[string]any); v["coverage"] != nil || v["name"] != "emb" {
		t.Fatalf("read %v", row)
	}
	// without a declaration no vector key is sent
	if _, err := r.write(ctx, c, vals{"name": "plain"}, nil); err != nil {
		t.Fatal(err)
	}
	if b, _ := (*got)[1].body.(map[string]any); b["vector"] != nil {
		t.Fatalf("vector sent without a declaration: %v", b)
	}
}

// EV-67: never_sample is an optional list without a default (unset = the default never-sample list).
func TestEventPolicyHasNeverSample(t *testing.T) {
	r := newEventPolicyResource().(*docResource)
	for _, f := range r.fields {
		if f.tf == "never_sample" {
			if f.kind != kStrings || f.required || f.def != nil {
				t.Fatalf("never_sample: %+v", f)
			}
			return
		}
	}
	t.Fatal("never_sample missing")
}

// PF-18: the interest signal and its per-role overrides are read back from the row.
func TestSchemaSettingsRowCarriesTheInterestSignal(t *testing.T) {
	rows := []map[string]any{{
		"eventName": "listing_created", "compatibility": "major",
		"interestSignal":       "none",
		"interestSignalByRole": map[string]any{"buyer": "normal"},
	}}
	got := schemaSettingsRow(rows, "listing_created")
	if got["interestSignal"] != "none" {
		t.Fatalf("got %v", got)
	}
	if m, ok := got["interestSignalByRole"].(map[string]any); !ok || m["buyer"] != "normal" {
		t.Fatalf("the per-role signals are read back: %v", got)
	}
}

// CS-6: a row keeps gpcRemoves and dntRemoves only where they differ from the built-in three, so a
// config that never named them reads back equal; the lists come back sorted and lower case.
func TestConsentRegionsKeepsSignalListsOnlyWhenCustom(t *testing.T) {
	rows := []any{
		map[string]any{"propertyId": "p", "region": "us", "mode": "opt_out",
			"gpcRemoves": []any{"research", "advertising", "clean_room"}, "dntRemoves": []any{"Research", "advertising", "clean_room"}},
		map[string]any{"propertyId": "p", "region": "de", "mode": "opt_in",
			"gpcRemoves": []any{"measurement", "advertising"}, "dntRemoves": []any{}},
	}
	got := consentRegions(rows, "p")
	de, us := got[0].(map[string]any), got[1].(map[string]any)
	if _, ok := us["gpcRemoves"]; ok {
		t.Fatalf("the built-in three is left out: %v", us)
	}
	if _, ok := us["dntRemoves"]; ok {
		t.Fatalf("case does not make it custom: %v", us)
	}
	if !reflect.DeepEqual(de["gpcRemoves"], []string{"advertising", "measurement"}) || !reflect.DeepEqual(de["dntRemoves"], []string{}) {
		t.Fatalf("a custom list is kept, sorted (and [] means nothing is removed): %v", de)
	}
}

// CS-2: purposeBasis is kept only where a row runs a purpose on another basis than consent, with
// short lower-case names, so a config that never named it reads back equal.
func TestConsentRegionsKeepsPurposeBasisOnlyWhenSet(t *testing.T) {
	rows := []any{
		map[string]any{"propertyId": "p", "region": "us", "mode": "opt_out", "purposeBasis": map[string]any{}},
		map[string]any{"propertyId": "p", "region": "de", "mode": "opt_in",
			"purposeBasis": map[string]any{"PURPOSE_ANALYTICS": "contract", "measurement": "legitimate_interest", "personalization": "consent"}},
	}
	got := consentRegions(rows, "p")
	de, us := got[0].(map[string]any), got[1].(map[string]any)
	if _, ok := us["purposeBasis"]; ok {
		t.Fatalf("an empty map is left out: %v", us)
	}
	want := map[string]string{"analytics": "contract", "measurement": "legitimate_interest"}
	if !reflect.DeepEqual(de["purposeBasis"], want) {
		t.Fatalf("consent is the default and short names are used: %v", de["purposeBasis"])
	}
}

// CS-6: acknowledge rides on the write, and only when it is set.
func TestConsentSettingsAcknowledge(t *testing.T) {
	var last map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		last = map[string]any{}
		_ = json.NewDecoder(r.Body).Decode(&last)
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)
	c := &Client{BaseURL: srv.URL, Token: "tok", Org: "o1"}
	d := newConsentSettingsResource().(*docResource)
	ctx := context.Background()
	if _, err := d.write(ctx, c, vals{"propertyId": "p1", "regions": []any{}, "acknowledge": []any{"gpc_below_required"}}, nil); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(last["acknowledge"], []any{"gpc_below_required"}) {
		t.Fatalf("sent %v", last)
	}
	if _, err := d.write(ctx, c, vals{"propertyId": "p1", "regions": []any{}}, nil); err != nil {
		t.Fatal(err)
	}
	if _, has := last["acknowledge"]; has {
		t.Fatalf("not sent when unset: %v", last)
	}
}

// RC-77: a slot's timeoutMs goes out on PUT and comes back on read, so an apply never clears it.
func TestRecommendationSlotKeepsTimeoutMs(t *testing.T) {
	var sent map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			_ = json.NewDecoder(r.Body).Decode(&sent)
			return
		}
		_ = json.NewEncoder(w).Encode([]any{sent})
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL}
	r := newRecommendationSlotResource().(*docResource)
	in := vals{"name": "home", "catalog": "shop", "timeoutMs": float64(250)}
	if _, err := r.write(context.Background(), c, in, nil); err != nil {
		t.Fatal(err)
	}
	if sent["timeoutMs"] != float64(250) {
		t.Fatalf("timeoutMs not sent: %v", sent)
	}
	got, err := r.read(context.Background(), c, vals{"name": "home"})
	if err != nil || got["timeoutMs"] != float64(250) {
		t.Fatalf("timeoutMs lost on read: %v %v", got, err)
	}
}

// EV-60: renames and deprecations are read back, and an empty one reads as unset.
func TestSchemaSettingsRowReadsRenamesAndDeprecations(t *testing.T) {
	rows := []map[string]any{
		{"eventName": "item_viewed", "compatibility": "major",
			"aliases":          []any{"listing_view"},
			"fieldAliases":     map[string]any{"listing": "item_id"},
			"deprecated":       map[string]any{"since": "2026-12-19T00:00:00Z", "replacement": "item_seen"},
			"deprecatedFields": map[string]any{"coupon": map[string]any{"since": "2026-12-19T00:00:00Z"}}},
		{"eventName": "plain", "compatibility": "major", "aliases": []any{}, "fieldAliases": map[string]any{},
			"deprecated": nil, "deprecatedFields": map[string]any{}},
	}
	got := schemaSettingsRow(rows, "item_viewed")
	if a, _ := got["aliases"].([]any); len(a) != 1 || a[0] != "listing_view" {
		t.Fatalf("aliases lost: %v", got)
	}
	if m, _ := got["fieldAliases"].(map[string]any); m["listing"] != "item_id" {
		t.Fatalf("field_aliases lost: %v", got)
	}
	if d, _ := got["deprecated"].(map[string]any); d["replacement"] != "item_seen" {
		t.Fatalf("deprecated lost: %v", got)
	}
	if _, ok := got["deprecatedFields"].(map[string]any)["coupon"]; !ok {
		t.Fatalf("deprecated_fields lost: %v", got)
	}
	plain := schemaSettingsRow(rows, "plain")
	for _, k := range []string{"aliases", "fieldAliases", "deprecated", "deprecatedFields"} {
		if _, set := plain[k]; set {
			t.Fatalf("%s should read as unset", k)
		}
	}
}
