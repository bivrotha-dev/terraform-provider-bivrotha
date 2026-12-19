package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestPropertyOriginsWritesTheDifference(t *testing.T) {
	live := []string{"tauri://localhost", "native"}
	var puts []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/properties/p1/origins" {
			t.Errorf("path %s", r.URL.Path)
		}
		if r.Method == http.MethodPut {
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			puts = append(puts, b)
			_, _ = w.Write([]byte(`{}`))
			return
		}
		rows := []map[string]string{}
		for _, o := range live {
			rows = append(rows, map[string]string{"origin": o})
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"origins": rows})
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, Org: "o1"}
	r := newPropertyOriginsResource().(*docResource)
	ctx := context.Background()

	got, err := r.read(ctx, c, vals{"propertyId": "p1"})
	if err != nil || !reflect.DeepEqual(got["origins"], []any{"native", "tauri://localhost"}) {
		t.Fatalf("read sorted: %v %v", got, err)
	}
	if _, err := r.write(ctx, c, vals{"propertyId": "p1", "origins": []any{"native", "app://x"}}, nil); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"orgId": "o1", "add": []any{"app://x"}, "remove": []any{"tauri://localhost"}}
	if len(puts) != 1 || !reflect.DeepEqual(puts[0], want) {
		t.Fatalf("put: %v", puts)
	}
	// already as wanted: no call
	if _, err := r.write(ctx, c, vals{"propertyId": "p1", "origins": []any{"tauri://localhost", "native"}}, nil); err != nil {
		t.Fatal(err)
	}
	if len(puts) != 1 {
		t.Fatalf("a no-op sent a PUT: %v", puts)
	}
	if err := r.del(ctx, c, vals{"propertyId": "p1"}); err != nil {
		t.Fatal(err)
	}
	if len(puts) != 2 || puts[1]["add"] != nil || len(puts[1]["remove"].([]any)) != 2 {
		t.Fatalf("destroy removes all: %v", puts)
	}
	live = nil
	if got, err := r.read(ctx, c, vals{"propertyId": "p1"}); got != nil || err != nil {
		t.Fatalf("no origins means gone: %v %v", got, err)
	}
}
