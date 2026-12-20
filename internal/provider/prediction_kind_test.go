package provider

import "testing"

// AJ-66: the resource takes the fields of the kinds beyond yes-or-no.
func TestPredictionResourceTakesTheKindFields(t *testing.T) {
	r, ok := newPredictionResource().(*docResource)
	if !ok {
		t.Fatal("not a docResource")
	}
	want := map[string]fieldKind{"kind": kString, "target": kJSON, "classes": kStrings, "uplift": kJSON}
	for _, f := range r.fields {
		if k, ok := want[f.tf]; ok {
			if f.kind != k || f.required {
				t.Errorf("%s: kind %v required %v", f.tf, f.kind, f.required)
			}
			delete(want, f.tf)
		}
	}
	for name := range want {
		t.Errorf("missing field %s", name)
	}
}
