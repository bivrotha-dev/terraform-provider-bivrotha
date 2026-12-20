package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// MK-9: the API returns the parameter inside the definition; the attribute reads it back when the
// configured definition does not hold it, and the definition keeps comparing equal to the plan.
func TestAudienceParameterReadsBackIntoTheAttribute(t *testing.T) {
	cfg := `{"version":2,"root":{"op":"leaf","predicate":{"type":"event","name":"item_saved","group":"$group","where":[],"op":"gte","count":1,"window_days":30}}}`
	live := map[string]any{
		"id": "a1", "name": "n", "purpose": "analytics",
		"definition": map[string]any{
			"version": float64(2), "parameter": "group",
			"root": map[string]any{"op": "leaf", "predicate": map[string]any{
				"type": "event", "name": "item_saved", "group": "$group", "where": []any{},
				"op": "gte", "count": float64(1), "window_days": float64(30)}},
		},
	}
	m := audienceModel{Definition: types.StringValue(cfg), Parameter: types.StringValue("group")}
	m.fill(live)
	if m.Parameter.ValueString() != "group" {
		t.Fatalf("parameter = %v", m.Parameter)
	}
	if m.Definition.ValueString() != cfg {
		t.Fatalf("definition drifted: %s", m.Definition.ValueString())
	}
	// configured inside the definition: the attribute stays null
	inside := `{"version":2,"parameter":"group","root":{"op":"leaf","predicate":{"type":"event","name":"item_saved","group":"$group","where":[],"op":"gte","count":1,"window_days":30}}}`
	m = audienceModel{Definition: types.StringValue(inside), Parameter: types.StringNull()}
	m.fill(live)
	if !m.Parameter.IsNull() || m.Definition.ValueString() != inside {
		t.Fatalf("parameter %v definition %s", m.Parameter, m.Definition.ValueString())
	}
	// an ordinary audience reads back no parameter
	delete(live["definition"].(map[string]any), "parameter")
	m = audienceModel{Definition: types.StringValue(cfg), Parameter: types.StringNull()}
	m.fill(live)
	if !m.Parameter.IsNull() {
		t.Fatalf("parameter = %v", m.Parameter)
	}
}
