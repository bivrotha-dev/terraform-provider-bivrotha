package provider

import (
	"strings"
	"testing"
)

func TestAudienceWarningsNamesTheSuggestionAndSkipsTheRest(t *testing.T) {
	row := map[string]any{"warnings": []any{
		map[string]any{"code": "unknown_event", "path": "definition.root.predicate.name", "name": "purchse", "suggestion": "purchase", "message": "No event named purchse"},
		map[string]any{"code": "matches_most_profiles", "estimate": 9.0, "profiles": 10.0},
	}}
	d := audienceWarnings(row)
	if len(d) != 1 || d.HasError() {
		t.Fatalf("want one warning, got %v", d)
	}
	if got := d[0].Detail(); !strings.Contains(got, "did you mean purchase?") {
		t.Fatalf("detail %q", got)
	}
	if len(audienceWarnings(map[string]any{})) != 0 {
		t.Fatal("no warnings, no diagnostics")
	}
}
