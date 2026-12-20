package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// PF-4: the org's rules and a property's are two resources over one endpoint. A scope whose rules
// are inherited reads as gone; write sends only the sections given, with the property when set.
func TestProfileStateRules(t *testing.T) {
	var last map[string]any
	var lastQuery, method string
	source := "org"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, lastQuery = r.Method, r.URL.RawQuery
		if r.Method == http.MethodPut {
			last = map[string]any{}
			_ = json.NewDecoder(r.Body).Decode(&last)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"source": source,
			"stored": map[string]any{"intent": map[string]any{"windowDays": 14}},
		})
	}))
	t.Cleanup(srv.Close)
	c := &Client{BaseURL: srv.URL, Token: "tok", Org: "o1"}
	d := newProfileStateRulesResource().(*docResource)
	ctx := context.Background()

	if _, err := d.write(ctx, c, vals{"intent": map[string]any{"windowDays": float64(14)}}, nil); err != nil {
		t.Fatal(err)
	}
	if _, has := last["property"]; has || last["orgId"] != "o1" {
		t.Fatalf("org write sent %v", last)
	}
	if lc, _ := last["lifecycle"].(map[string]any); lc == nil || len(lc) != 0 {
		t.Fatalf("an unset section is sent empty so it returns to its defaults: %v", last)
	}
	if _, err := d.write(ctx, c, vals{"propertyId": "p1"}, nil); err != nil || last["property"] != "p1" {
		t.Fatalf("property write sent %v %v", last, err)
	}

	got, err := d.read(ctx, c, vals{})
	if err != nil || got == nil || got["lifecycle"] == nil {
		t.Fatalf("org read %v %v", got, err)
	}
	if in, _ := got["intent"].(map[string]any); in["windowDays"] != float64(14) {
		t.Fatalf("org read intent %v", got)
	}
	// the property has no rules of its own: the API answers the org's, so it is gone
	if got, err := d.read(ctx, c, vals{"propertyId": "p1"}); err != nil || got != nil {
		t.Fatalf("an inherited scope must read as gone: %v %v", got, err)
	}
	source = "property"
	if got, err := d.read(ctx, c, vals{"propertyId": "p1"}); err != nil || got["propertyId"] != "p1" {
		t.Fatalf("property read %v %v", got, err)
	}
	if err := d.del(ctx, c, vals{"propertyId": "p1"}); err != nil || method != http.MethodDelete || lastQuery != "org=o1&orgId=o1&property=p1" {
		t.Fatalf("delete %s ?%s %v", method, lastQuery, err)
	}
	if d.id(vals{}) != "org" || d.id(vals{"propertyId": "p1"}) != "p1" {
		t.Fatal("the id is the scope")
	}
}
