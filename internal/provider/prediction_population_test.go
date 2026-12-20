package provider

import "testing"

func TestPopulationIDReadsEveryStoredForm(t *testing.T) {
	const id = "0190a1b2-c3d4-4e5f-8a9b-0c1d2e3f4a5b"
	for name, in := range map[string]any{
		"object": map[string]any{"audience_id": id},
		"bare":   id,
	} {
		if got := populationID(in); got != id {
			t.Errorf("%s: got %q", name, got)
		}
	}
	for _, in := range []any{nil, map[string]any{"definition": map[string]any{}}, 3.0} {
		if got := populationID(in); got != "" {
			t.Errorf("%v: got %q, want empty", in, got)
		}
	}
}
