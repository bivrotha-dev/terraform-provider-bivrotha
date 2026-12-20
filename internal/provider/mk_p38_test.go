package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// MK-57: create posts the link, an update patches only what can change, an archived link reads as gone.
func TestCampaignLink(t *testing.T) {
	var method, path string
	var last map[string]any
	archived := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.Path
		last = map[string]any{}
		if r.Method == http.MethodPost || r.Method == http.MethodPatch {
			_ = json.NewDecoder(r.Body).Decode(&last)
		}
		row := map[string]any{"ref": "abcdef123456", "touchType": "giveaway", "touchId": "g1", "url": "https://x.test/?bv_ref=abcdef123456"}
		if archived {
			row["archivedAt"] = "2026-12-01T00:00:00Z"
		}
		_ = json.NewEncoder(w).Encode(row)
	}))
	t.Cleanup(srv.Close)
	c := &Client{BaseURL: srv.URL, Token: "tok", Org: "o1"}
	d := newCampaignLinkResource().(*docResource)
	ctx := context.Background()

	v := vals{"ref": "abcdef123456", "touchType": "giveaway", "touchId": "g1", "url": "ignored"}
	if _, err := d.write(ctx, c, v, nil); err != nil || method != http.MethodPost || path != "/api/v1/links" {
		t.Fatalf("create %s %s %v", method, path, err)
	}
	if _, has := last["url"]; has || last["touchType"] != "giveaway" {
		t.Fatalf("create sent %v", last)
	}
	if _, err := d.write(ctx, c, vals{"ref": "abcdef123456", "campaign": "dec"}, vals{}); err != nil || method != http.MethodPatch || last["campaign"] != "dec" {
		t.Fatalf("update %s %v %v", method, last, err)
	}
	if got, err := d.read(ctx, c, v); err != nil || got["touchId"] != "g1" {
		t.Fatalf("read %v %v", got, err)
	}
	archived = true
	if got, err := d.read(ctx, c, v); err != nil || got != nil {
		t.Fatalf("an archived link reads as gone: %v %v", got, err)
	}
	if err := d.del(ctx, c, v); err != nil || method != http.MethodDelete || path != "/api/v1/links/abcdef123456" {
		t.Fatalf("delete %s %s %v", method, path, err)
	}
}

// MK-59: the code is the identity (case ignored); write PUTs it; delete names it.
func TestAttributionCode(t *testing.T) {
	var method, query string
	var last map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, query = r.Method, r.URL.RawQuery
		if r.Method == http.MethodPut {
			last = map[string]any{}
			_ = json.NewDecoder(r.Body).Decode(&last)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"code": "stream10", "touchType": "creator", "touchId": "cr_7"})
	}))
	t.Cleanup(srv.Close)
	c := &Client{BaseURL: srv.URL, Token: "tok", Org: "o1"}
	d := newAttributionCodeResource().(*docResource)
	ctx := context.Background()

	if id := d.id(vals{"code": " STREAM10 "}); id != "stream10" {
		t.Fatalf("id %q", id)
	}
	if _, err := d.write(ctx, c, vals{"code": "STREAM10", "touchType": "creator", "touchId": "cr_7"}, nil); err != nil || method != http.MethodPut || last["touchId"] != "cr_7" {
		t.Fatalf("write %s %v %v", method, last, err)
	}
	if got, err := d.read(ctx, c, vals{"code": "STREAM10"}); err != nil || got["touchType"] != "creator" {
		t.Fatalf("read %v %v", got, err)
	}
	if err := d.del(ctx, c, vals{"code": "STREAM10"}); err != nil || method != http.MethodDelete || query != "code=STREAM10&org=o1&orgId=o1" {
		t.Fatalf("delete %s ?%s %v", method, query, err)
	}
}
