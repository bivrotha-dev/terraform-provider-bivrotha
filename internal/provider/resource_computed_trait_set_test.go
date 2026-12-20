package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// MK-92: the set resource installs with merge by default, reads back as installed only when the
// org has every trait of the set, and a destroy removes nothing.
func setServer(t *testing.T, rows string, seen *[]string) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*seen = append(*seen, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
		w.Header().Set("content-type", "application/json")
		if r.Method == http.MethodGet {
			_, _ = w.Write([]byte(rows))
			return
		}
		_, _ = w.Write([]byte(`{"set":"listing_priors","version":1,"installed":[],"kept":[],"missingEvents":[]}`))
	}))
	t.Cleanup(srv.Close)
	return &Client{BaseURL: srv.URL}
}

func TestComputedTraitSetInstallsWithMerge(t *testing.T) {
	var seen []string
	c := setServer(t, `[]`, &seen)
	r := newComputedTraitSetResource().(*docResource)
	if _, err := r.write(context.Background(), c, vals{"name": "listing_priors"}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := r.write(context.Background(), c, vals{"name": "conversation_signals", "version": float64(2), "merge": false}, nil); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 2 || !strings.Contains(seen[0], "/computed-traits/sets/listing_priors?") || !strings.Contains(seen[0], "merge=true") {
		t.Fatalf("seen = %v", seen)
	}
	if !strings.Contains(seen[1], "/computed-traits/sets/conversation_signals?") || !strings.Contains(seen[1], "version=2") || strings.Contains(seen[1], "merge") {
		t.Fatalf("seen = %v", seen)
	}
}

func TestComputedTraitSetReadsOnlyAFullInstall(t *testing.T) {
	var seen []string
	rows := []map[string]any{
		{"name": "listing_priors", "version": 1, "traits": []string{"a", "b"}, "installedVersion": 1, "installedTraits": 2},
		{"name": "conversation_signals", "version": 1, "traits": []string{"a", "b"}, "installedVersion": nil, "installedTraits": 1},
	}
	b, _ := json.Marshal(rows)
	c := setServer(t, string(b), &seen)
	r := newComputedTraitSetResource().(*docResource)
	got, err := r.read(context.Background(), c, vals{"name": "listing_priors"})
	if err != nil || got == nil || got["name"] != "listing_priors" {
		t.Fatalf("got %v, %v", got, err)
	}
	if gone, err := r.read(context.Background(), c, vals{"name": "conversation_signals"}); err != nil || gone != nil {
		t.Fatalf("a partial install is not installed: %v, %v", gone, err)
	}
}

func TestComputedTraitSetDestroyKeepsTheTraits(t *testing.T) {
	r := newComputedTraitSetResource().(*docResource)
	err := r.del(context.Background(), nil, vals{"name": "listing_priors"})
	if _, ok := err.(keptErr); !ok {
		t.Fatalf("del = %v", err)
	}
}
