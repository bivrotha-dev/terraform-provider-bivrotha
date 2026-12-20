package provider

import (
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestInterestSettingsDefaultsMatchTheAPI(t *testing.T) {
	r := newInterestSettingsResource().(*docResource)
	if r.typ != "interest_settings" {
		t.Fatalf("type %q", r.typ)
	}
	seen := map[string]bool{}
	for _, f := range r.fields {
		seen[f.api] = true
		if f.kind == kJSON {
			continue
		}
		if d, ok := interestSettingsDefaults[f.api]; !ok || d != f.def {
			t.Errorf("%s: default %v, the API says %v", f.api, f.def, d)
		}
	}
	for k := range interestSettingsDefaults {
		if !seen[k] {
			t.Errorf("%s has no field", k)
		}
	}
	for _, k := range interestSettingsDocs {
		if !seen[k] {
			t.Errorf("%s has no field", k)
		}
	}
}

// The body is a merge-patch: unset fields are null (their default) and a stored map key the configuration
// no longer names is removed with null, the keys it names are sent as they are.
func TestInterestSettingsBodyIsAMergePatch(t *testing.T) {
	stored := vals{"eventWeights": map[string]any{"item_viewed": 1.0, "offer_made": 5.0}, "halfLifeDays": map[string]any{"era": 365.0}}
	v := vals{"eventWeights": map[string]any{"offer_made": 6.0}, "defaultEventWeight": 2.0,
		"afterPurchase": []any{map[string]any{"node": "private/category/coat", "mode": "satisfied", "days": 30.0}}}
	b := interestSettingsBody(v, stored)
	if !reflect.DeepEqual(b["eventWeights"], vals{"item_viewed": nil, "offer_made": 6.0}) {
		t.Errorf("eventWeights: %v", b["eventWeights"])
	}
	if !reflect.DeepEqual(b["halfLifeDays"], vals{"era": nil}) {
		t.Errorf("halfLifeDays: %v", b["halfLifeDays"])
	}
	if b["defaultEventWeight"] != 2.0 || b["defaultPrivateHalfLifeDays"] != 90.0 || b["defaultAfterPurchase"] != "boost" {
		t.Errorf("scalars: %v", b)
	}
	if b["purchaseEvents"] != nil || b["interestAttributes"] != nil {
		t.Errorf("unset documents must be null: %v", b)
	}
	if _, ok := b["afterPurchase"].([]any); !ok {
		t.Errorf("afterPurchase: %v", b["afterPurchase"])
	}
}

func TestPropertyInterestAttributesReadAndWrite(t *testing.T) {
	m := propertyModel{InterestAttributes: types.StringValue(`[ {"attribute":"era"} ]`)}
	// the same list in other formatting keeps the configured text
	m.fillInterestAttributes(map[string]any{"interestAttributes": []any{map[string]any{"attribute": "era"}}, "interestAttributesInherited": false})
	if m.InterestAttributes.ValueString() != `[ {"attribute":"era"} ]` {
		t.Errorf("text changed: %s", m.InterestAttributes.ValueString())
	}
	// inherited from the org: null
	m.fillInterestAttributes(map[string]any{"interestAttributes": []any{}, "interestAttributesInherited": true})
	if !m.InterestAttributes.IsNull() {
		t.Errorf("inherited must read as null: %v", m.InterestAttributes)
	}
	// a list row has no attributes: nothing changes
	m.InterestAttributes = types.StringValue(`[]`)
	m.fillInterestAttributes(map[string]any{"id": "p1"})
	if m.InterestAttributes.ValueString() != `[]` {
		t.Errorf("a list row must not change it")
	}
	body := map[string]any{}
	m.InterestAttributes = types.StringNull()
	if err := m.interestAttributes(body); err != nil || body["interestAttributes"] != nil {
		t.Errorf("null must follow the org: %v %v", body, err)
	}
	m.InterestAttributes = types.StringValue(`{`)
	if err := m.interestAttributes(body); err == nil {
		t.Errorf("bad JSON must fail")
	}
}
