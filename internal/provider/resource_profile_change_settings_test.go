package provider

import "testing"

func TestProfileChangeSettingsDefaultsMatchTheAPI(t *testing.T) {
	r := newProfileChangeSettingsResource().(*docResource)
	if r.typ != "profile_change_settings" {
		t.Fatalf("type %q", r.typ)
	}
	seen := map[string]bool{}
	for _, f := range r.fields {
		seen[f.api] = true
		if f.api == "models" { // per-model rules have no scalar default: absent is {}
			if f.kind != kJSON {
				t.Errorf("models must be a JSON field")
			}
			continue
		}
		if d, ok := profileChangeDefaults[f.api]; !ok || d != f.def {
			t.Errorf("%s: default %v, the API says %v", f.api, f.def, d)
		}
	}
	if !seen["models"] {
		t.Error("models has no field")
	}
	for k := range profileChangeDefaults {
		if !seen[k] {
			t.Errorf("%s has no field", k)
		}
	}
}
