package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// MK-54: a property with the built-in list reads as gone; the answer's primary and null value field
// are not drift; write sends the property and the list; destroy resets.
func TestPropertyConversions(t *testing.T) {
	var last map[string]any
	var method, query string
	builtIn := true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, query = r.Method, r.URL.RawQuery
		if r.Method == http.MethodPut {
			last = map[string]any{}
			_ = json.NewDecoder(r.Body).Decode(&last)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"propertyId": "p1",
			"builtIn":    builtIn,
			"conversions": []any{
				map[string]any{"event": "signup", "valueAttr": nil, "primary": true},
				map[string]any{"event": "booking", "valueAttr": "fee", "primary": false},
			},
		})
	}))
	t.Cleanup(srv.Close)
	c := &Client{BaseURL: srv.URL, Token: "tok", Org: "o1"}
	d := newPropertyConversionsResource().(*docResource)
	ctx := context.Background()

	list := []any{map[string]any{"event": "signup"}, map[string]any{"event": "booking", "valueAttr": "fee"}}
	if _, err := d.write(ctx, c, vals{"propertyId": "p1", "conversions": list}, nil); err != nil {
		t.Fatal(err)
	}
	if last["propertyId"] != "p1" || len(last["conversions"].([]any)) != 2 {
		t.Fatalf("write sent %v", last)
	}
	if got, err := d.read(ctx, c, vals{"propertyId": "p1"}); err != nil || got != nil {
		t.Fatalf("a built-in list reads as gone: %v %v", got, err)
	}
	builtIn = false
	got, err := d.read(ctx, c, vals{"propertyId": "p1"})
	if err != nil || got == nil {
		t.Fatalf("read %v %v", got, err)
	}
	if !jsonEqual(got["conversions"], list) {
		t.Fatalf("the default primary and a null value field are not drift: %v", got["conversions"])
	}
	if err := d.del(ctx, c, vals{"propertyId": "p1"}); err != nil || method != http.MethodDelete || query != "org=o1&orgId=o1&propertyId=p1" {
		t.Fatalf("delete %s ?%s %v", method, query, err)
	}
}

// MK-53: a type is found by name in the list; delete names it.
func TestAttributionTouchType(t *testing.T) {
	var method, query string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, query = r.Method, r.URL.RawQuery
		_ = json.NewEncoder(w).Encode(map[string]any{"touchTypes": []any{
			map[string]any{"name": "partner", "urlParam": "p", "lookbackDays": 14},
			map[string]any{"name": "referral", "attribute": "code"},
		}})
	}))
	t.Cleanup(srv.Close)
	c := &Client{BaseURL: srv.URL, Token: "tok", Org: "o1"}
	d := newAttributionTouchTypeResource().(*docResource)
	ctx := context.Background()

	got, err := d.read(ctx, c, vals{"name": "referral"})
	if err != nil || got["attribute"] != "code" {
		t.Fatalf("read %v %v", got, err)
	}
	if got, err := d.read(ctx, c, vals{"name": "gone"}); err != nil || got != nil {
		t.Fatalf("an unknown type reads as gone: %v %v", got, err)
	}
	if err := d.del(ctx, c, vals{"name": "partner"}); err != nil || method != http.MethodDelete || query != "name=partner&org=o1&orgId=o1" {
		t.Fatalf("delete %s ?%s %v", method, query, err)
	}
}
