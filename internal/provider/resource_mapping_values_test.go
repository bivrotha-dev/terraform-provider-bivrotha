package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestMappingValuesIDRoundTrips(t *testing.T) {
	r := newMappingValuesResource().(*docResource)
	v := vals{"eventName": "listing_viewed", "field": "/category"}
	if id := r.id(v); id != "listing_viewed|category" {
		t.Fatalf("id %q", id)
	}
	got := r.fromID("|brand")
	if !reflect.DeepEqual(got, vals{"field": "brand"}) {
		t.Fatalf("got %v", got)
	}
}

func TestMappingValuesReadPagesAndWriteReplaces(t *testing.T) {
	var puts []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/mappings/values" {
			http.Error(w, "bad", http.StatusBadRequest)
			return
		}
		if r.Method == http.MethodPut {
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			puts = append(puts, b)
			_, _ = w.Write([]byte(`{}`))
			return
		}
		if r.URL.Query().Get("cursor") == "" {
			_, _ = w.Write([]byte(`{"items":[{"value":"Sneakers","node":"a"}],"nextCursor":"c1"}`))
			return
		}
		_, _ = w.Write([]byte(`{"items":[{"value":"Boots","node":"b"}],"nextCursor":null}`))
	}))
	defer srv.Close()
	r := newMappingValuesResource().(*docResource)
	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	got, err := r.read(context.Background(), c, vals{"field": "category"})
	want := map[string]any{"Sneakers": "a", "Boots": "b"}
	if err != nil || got == nil || !reflect.DeepEqual(got["map"], want) {
		t.Fatalf("got %v, %v", got, err)
	}
	if _, err := r.write(context.Background(), c, vals{"field": "category", "map": want}, nil); err != nil {
		t.Fatal(err)
	}
	if len(puts) != 1 || puts[0]["mode"] != "replace" {
		t.Fatalf("puts %v", puts)
	}
	if err := r.del(context.Background(), c, vals{"field": "category"}); err != nil {
		t.Fatal(err)
	}
	gone := puts[1]["map"].(map[string]any)
	if puts[1]["mode"] != "merge" || gone["Sneakers"] != nil || len(gone) != 2 {
		t.Fatalf("delete put %v", puts[1])
	}
}
