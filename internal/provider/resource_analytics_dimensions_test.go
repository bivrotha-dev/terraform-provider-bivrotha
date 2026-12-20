package provider

import (
	"reflect"
	"testing"
)

func TestAnalyticsDimensionsBodyIsTheWholeTruth(t *testing.T) {
	// nothing configured: the empty list, so removing the argument stops every path being kept
	if got := analyticsDimensionsBody(vals{}); !reflect.DeepEqual(got, vals{"dimensions": []any{}}) {
		t.Fatalf("empty: %v", got)
	}
	list := []any{map[string]any{"event": "listing_created", "path": "item.category"}}
	if got := analyticsDimensionsBody(vals{"dimensions": list}); !reflect.DeepEqual(got["dimensions"], list) {
		t.Fatalf("set: %v", got)
	}
}

func TestAnalyticsDimensionsIsOnePerOrg(t *testing.T) {
	r := newAnalyticsDimensionsResource().(*docResource)
	if r.typ != "analytics_dimensions" || r.id(vals{}) != "analytics_dimensions" || len(r.fromID("analytics_dimensions")) != 0 {
		t.Fatal("the resource is a singleton")
	}
}
