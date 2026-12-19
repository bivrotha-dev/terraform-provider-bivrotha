package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestPropertyAppClientsPutsTheModeAndTheApps(t *testing.T) {
	mode := "attested"
	var puts []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/properties/p1/app-clients" {
			t.Errorf("path %s", r.URL.Path)
		}
		if r.Method == http.MethodPut {
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			puts = append(puts, b)
			_, _ = w.Write([]byte(`{}`))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"propertyId": "p1", "mode": mode, "clients": []any{}})
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, Org: "o1"}
	r := newPropertyAppClientsResource().(*docResource)
	ctx := context.Background()

	got, err := r.read(ctx, c, vals{"propertyId": "p1"})
	if err != nil || got["mode"] != "attested" {
		t.Fatalf("read: %v %v", got, err)
	}
	apps := []any{map[string]any{"platform": "ios", "appId": "com.example.app",
		"attestation": map[string]any{"provider": "ios_attest", "teamId": "ABCDE12345"}}}
	if _, err := r.write(ctx, c, vals{"propertyId": "p1", "mode": "attested", "clients": apps}, nil); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"orgId": "o1", "mode": "attested", "clients": apps}
	if len(puts) != 1 || !reflect.DeepEqual(puts[0], want) {
		t.Fatalf("put: %v", puts)
	}
	// nothing given: the default mode and no apps
	if _, err := r.write(ctx, c, vals{"propertyId": "p1"}, nil); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(puts[1], map[string]any{"orgId": "o1", "mode": "visitor_token", "clients": []any{}}) {
		t.Fatalf("defaults: %v", puts[1])
	}
	if err := r.del(ctx, c, vals{"propertyId": "p1"}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(puts[2], map[string]any{"orgId": "o1", "mode": "open", "clients": []any{}}) {
		t.Fatalf("destroy: %v", puts[2])
	}
}
