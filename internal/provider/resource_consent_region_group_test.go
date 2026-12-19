package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestConsentRegionGroup(t *testing.T) {
	var method, path string
	var last map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.Path
		last = nil
		if r.Body != nil {
			_ = json.NewDecoder(r.Body).Decode(&last)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"builtin": []any{},
			"custom": []any{
				map[string]any{"name": "OPT_IN", "members": []any{"uk", "EEA", "CA-QC", "UK"}, "description": "mine"},
				map[string]any{"name": "OTHER_GROUP", "members": []any{"DE"}},
			},
		})
	}))
	t.Cleanup(srv.Close)
	c := &Client{BaseURL: srv.URL, Token: "tok", Org: "o1"}
	d := newConsentRegionGroupResource().(*docResource)
	ctx := context.Background()

	if _, err := d.write(ctx, c, vals{"name": "opt_in", "members": []any{"uk", "EEA", "uk"}, "description": "mine"}, nil); err != nil {
		t.Fatal(err)
	}
	if method != http.MethodPut || path != "/api/v1/consent/region-groups/OPT_IN" {
		t.Fatalf("write called %s %s", method, path)
	}
	if !reflect.DeepEqual(last["members"], []any{"EEA", "UK"}) || last["orgId"] != "o1" || last["description"] != "mine" {
		t.Fatalf("write sent %v", last)
	}
	got, err := d.read(ctx, c, vals{"name": "OPT_IN"})
	if err != nil || got == nil {
		t.Fatalf("read %v %v", got, err)
	}
	if !reflect.DeepEqual(got["members"], []any{"CA-QC", "EEA", "UK"}) || got["description"] != "mine" {
		t.Fatalf("read %v", got)
	}
	if got, err := d.read(ctx, c, vals{"name": "GONE_GROUP"}); err != nil || got != nil {
		t.Fatalf("a group the API does not list reads as absent: %v %v", got, err)
	}
	if err := d.del(ctx, c, vals{"name": "OPT_IN"}); err != nil {
		t.Fatal(err)
	}
	if method != http.MethodDelete || path != "/api/v1/consent/region-groups/OPT_IN" {
		t.Fatalf("delete called %s %s", method, path)
	}
}
