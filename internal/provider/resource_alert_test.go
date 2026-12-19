package provider

import (
	"reflect"
	"testing"
)

func TestAlertRuleBodySendsNullForUnsetFields(t *testing.T) {
	body := alertRuleBody(vals{"kind": "volume_zero", "enabled": true, "threshold": 10.0})
	rules := body["rules"].([]any)
	r := rules[0].(vals)
	if r["kind"] != "volume_zero" || r["threshold"] != 10.0 || r["enabled"] != true {
		t.Fatalf("set fields: %v", r)
	}
	for _, k := range []string{"windowMinutes", "severity", "mutedUntil", "renotifyMinutes"} {
		if x, ok := r[k]; !ok || x != nil {
			t.Fatalf("%s must be sent as null so removing it resets the default, got %v", k, r[k])
		}
	}
}

func TestAlertRuleScopeAndID(t *testing.T) {
	if alertRuleQuery(vals{"kind": "cmp_down"}) != nil {
		t.Fatal("an org rule has no property in its query")
	}
	if got := alertRuleQuery(vals{"propertyId": "p1"}).Get("propertyId"); got != "p1" {
		t.Fatalf("property query: %q", got)
	}
	r := newAlertRuleResource().(*docResource)
	if id := r.id(vals{"kind": "cmp_down"}); id != "org/cmp_down" {
		t.Fatalf("org id: %s", id)
	}
	if got := r.fromID("p1/volume_zero"); !reflect.DeepEqual(got, vals{"propertyId": "p1", "kind": "volume_zero"}) {
		t.Fatalf("import id: %v", got)
	}
	if got := r.fromID("org/volume_zero"); !reflect.DeepEqual(got, vals{"kind": "volume_zero"}) {
		t.Fatalf("org import id: %v", got)
	}
}

func TestAlertChannelBodyAlwaysSendsTheFilter(t *testing.T) {
	create := alertChannelBody(vals{"kind": "webhook", "target": "https://hooks.example.com/x"}, true)
	if create["kind"] != "webhook" || !reflect.DeepEqual(create["filter"], vals{}) {
		t.Fatalf("create: %v", create)
	}
	if _, ok := create["active"]; ok {
		t.Fatalf("create does not send active: %v", create)
	}
	update := alertChannelBody(vals{"target": "https://hooks.example.com/x", "active": false,
		"filter": map[string]any{"environments": []any{"prod"}}}, false)
	if update["active"] != false || update["filter"] == nil {
		t.Fatalf("update: %v", update)
	}
	if _, ok := update["kind"]; ok {
		t.Fatalf("a channel's kind never changes: %v", update)
	}
}
