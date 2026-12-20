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
		if f.kind == kJSON { // documents have no scalar default: absent is {} or []
			continue
		}
		if d, ok := profileChangeDefaults[f.api]; !ok || d != f.def {
			t.Errorf("%s: default %v, the API says %v", f.api, f.def, d)
		}
	}
	for _, k := range []string{"models", "interestRules", "kindsDisabled", "scoreDeltas"} {
		if !seen[k] {
			t.Errorf("%s has no field", k)
		}
	}
	for k := range profileChangeDefaults {
		if !seen[k] {
			t.Errorf("%s has no field", k)
		}
	}
}
