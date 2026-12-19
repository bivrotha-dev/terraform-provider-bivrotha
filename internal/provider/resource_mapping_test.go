package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestMappingKeyIsTheSortedMatchObject(t *testing.T) {
	if matchKey(nil) != "" {
		t.Fatal("no match is the empty key")
	}
	a := matchKey(map[string]any{"oneOf": []any{"a", "b"}})
	if a != `{"oneOf":["a","b"]}` {
		t.Fatalf("got %s", a)
	}
}

func TestMappingResourceFindsTheRuleByFieldAndMatch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/mappings" || r.URL.Query().Get("event") != "listing_viewed" {
			http.Error(w, "bad", http.StatusBadRequest)
			return
		}
		_, _ = w.Write([]byte(`[
			{"id":"1","eventName":"listing_viewed","sourcePath":"/category","taxonomyNodeId":"a","match":null,"weight":1},
			{"id":"2","eventName":"listing_viewed","sourcePath":"/category","taxonomyNodeId":"b","match":{"prefix":"sneak"},"weight":1}]`))
	}))
	defer srv.Close()
	r := newMappingResource().(*docResource)
	c := &Client{BaseURL: srv.URL, HTTP: srv.Client()}
	got, err := r.read(context.Background(), c, vals{"eventName": "listing_viewed", "sourcePath": "/category",
		"match": map[string]any{"prefix": "sneak"}})
	if err != nil || got == nil || got["taxonomyNodeId"] != "b" {
		t.Fatalf("got %v, %v", got, err)
	}
	none, err := r.read(context.Background(), c, vals{"eventName": "listing_viewed", "sourcePath": "/category"})
	if err != nil || none["taxonomyNodeId"] != "a" {
		t.Fatalf("got %v, %v", none, err)
	}
}

func TestMappingIDRoundTrips(t *testing.T) {
	r := newMappingResource().(*docResource)
	v := vals{"eventName": "e", "sourcePath": "/c/d", "match": map[string]any{"equals": "x"}}
	if got := r.fromID(r.id(v)); !reflect.DeepEqual(got, v) {
		t.Fatalf("got %v", got)
	}
}
