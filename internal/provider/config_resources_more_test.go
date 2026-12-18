package provider

import (
	"context"
	"reflect"
	"testing"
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
		"sdk_config", "event_policy", "schema_settings"} {
		if !names[n] {
			t.Errorf("%s not registered", n)
		}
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
