package provider

import (
	"reflect"
	"testing"
)

func TestAnalyticsSettingsBodyIsTheWholeTruth(t *testing.T) {
	// nothing configured: UTC and monday, so removing an argument restores the default
	if got := analyticsSettingsBody(vals{}); !reflect.DeepEqual(got, vals{"tz": "UTC", "weekStart": "monday"}) {
		t.Fatalf("empty: %v", got)
	}
	got := analyticsSettingsBody(vals{"tz": "America/New_York", "weekStart": "sunday"})
	if got["tz"] != "America/New_York" || got["weekStart"] != "sunday" {
		t.Fatalf("set: %v", got)
	}
}

func TestAnalyticsSettingsIsOnePerOrg(t *testing.T) {
	r := newAnalyticsSettingsResource().(*docResource)
	if r.id(vals{}) != "analytics_settings" || len(r.fromID("analytics_settings")) != 0 {
		t.Fatal("the resource is a singleton")
	}
}
