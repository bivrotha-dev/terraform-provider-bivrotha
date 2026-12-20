package provider

import "testing"

// PF-38: the property's mapping mode defaults to auto, the event's own is unset (follows the property).
func TestAspectsModeFields(t *testing.T) {
	has := func(r *docResource, tf string) field {
		for _, f := range r.fields {
			if f.tf == tf {
				return f
			}
		}
		t.Fatalf("%s missing", tf)
		return field{}
	}
	if f := has(newEventPolicyResource().(*docResource), "aspects_mode"); f.def != "auto" || f.required {
		t.Fatalf("aspects_mode: %+v", f)
	}
	if f := has(newSchemaSettingsResource().(*docResource), "aspects"); f.def != nil || f.required {
		t.Fatalf("aspects: %+v", f)
	}
}

func TestSchemaSettingsRowCarriesTheAspectsMode(t *testing.T) {
	rows := []map[string]any{{"eventName": "page_view", "compatibility": "major", "aspects": "explicit"}}
	if got := schemaSettingsRow(rows, "page_view"); got["aspects"] != "explicit" {
		t.Fatalf("aspects: %v", got)
	}
}
