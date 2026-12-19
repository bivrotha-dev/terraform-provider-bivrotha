package provider

import (
	"reflect"
	"testing"
)

func TestChangedWeightsListsWhatTheOrgChangedAndWhatTheConfigNames(t *testing.T) {
	r := vals{
		"signalWeights": map[string]any{
			"taste":      map[string]any{"item_viewed": 1.0, "item_saved": 2.0},
			"popularity": map[string]any{"item_viewed": 1.0, "offer_made": 10.0},
		},
		"defaults": map[string]any{
			"taste":      map[string]any{"item_viewed": 1.0, "item_saved": 2.0},
			"popularity": map[string]any{"item_viewed": 1.0, "offer_made": 3.0},
		},
	}
	got := changedWeights(r, nil)
	want := map[string]any{"popularity": map[string]any{"offer_made": 10.0}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	named := map[string]any{"taste": map[string]any{"item_saved": 2.0}}
	got = changedWeights(r, named)
	want["taste"] = map[string]any{"item_saved": 2.0}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("a default the config spells out reads back: got %v want %v", got, want)
	}
}

func TestWeightsPutResetsWhatTheConfigDropped(t *testing.T) {
	want := map[string]any{"taste": map[string]any{"item_saved": 5.0}}
	prior := map[string]any{
		"taste":      map[string]any{"item_saved": 4.0},
		"popularity": map[string]any{"offer_made": 10.0},
	}
	got := weightsPut(want, prior)
	exp := map[string]any{
		"taste":      map[string]any{"item_saved": 5.0},
		"popularity": map[string]any{"offer_made": nil},
	}
	if !reflect.DeepEqual(got, exp) {
		t.Fatalf("got %v want %v", got, exp)
	}
	if got := weightsPut(nil, nil); len(got) != 0 {
		t.Fatalf("nothing to send: %v", got)
	}
}
