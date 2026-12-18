package provider

import (
	"context"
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
		"sdk_config", "event_policy", "schema_settings", "member_policy", "preference_centre"} {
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
			"sensitive": map[string]any{"email": []any{"support"}}},
	}
	got := schemaSettingsRow(rows, "purchase")
	if got["compatibility"] != "minor" || got["eventName"] != "purchase" {
		t.Fatalf("got %v", got)
	}
	if schemaSettingsRow(rows, "missing") != nil {
		t.Fatal("an event never saved has no state")
	}
}
