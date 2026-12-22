package provider

import (
	"reflect"
	"testing"
)

func TestWithDimensionKeepsTheOthers(t *testing.T) {
	a := dimensionPair{"listing_created", "item.category"}
	b := dimensionPair{"*", "plan"}
	if got, changed := withDimension([]dimensionPair{b}, a, true); !changed || !reflect.DeepEqual(got, []dimensionPair{b, a}) {
		t.Fatalf("add: %v %v", got, changed)
	}
	if got, changed := withDimension([]dimensionPair{b, a}, a, true); changed || len(got) != 2 {
		t.Fatalf("add of a declared pair writes nothing: %v %v", got, changed)
	}
	if got, changed := withDimension([]dimensionPair{b, a}, a, false); !changed || !reflect.DeepEqual(got, []dimensionPair{b}) {
		t.Fatalf("remove: %v %v", got, changed)
	}
	if _, changed := withDimension([]dimensionPair{b}, a, false); changed {
		t.Fatal("removing a pair that is not declared writes nothing")
	}
}

func TestAnalyticsDimensionIDRoundTrips(t *testing.T) {
	for _, p := range []dimensionPair{{"listing_created", "item.category"}, {"*", "plan"}, {"a:b", "x.y"}} {
		got := splitDimensionID(dimensionID(p.Event, p.Path))
		if got["event"] != p.Event || got["path"] != p.Path {
			t.Fatalf("%v -> %v", p, got)
		}
	}
	r := newAnalyticsDimensionResource().(*docResource)
	if r.typ != "analytics_dimension" || r.id(vals{"event": "*", "path": "plan"}) != "*:plan" {
		t.Fatal("id")
	}
}
