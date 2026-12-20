package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// CS-30 / CS-37: the two per-property consent options are sent on write, read back, default when
// the API leaves them out, and reset by destroy.
func TestConsentSettingsOptions(t *testing.T) {
	var last map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			last = map[string]any{}
			_ = json.NewDecoder(r.Body).Decode(&last)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"regions":       []any{map[string]any{"propertyId": "p1", "region": "eu", "mode": "opt_in"}},
			"cmpWithdrawal": "erase",
			"onRevoke":      "strip_purpose",
		})
	}))
	t.Cleanup(srv.Close)
	c := &Client{BaseURL: srv.URL, Token: "tok", Org: "o1"}
	d := newConsentSettingsResource().(*docResource)
	ctx := context.Background()

	if _, err := d.write(ctx, c, vals{"propertyId": "p1", "regions": []any{}, "cmpWithdrawal": "erase", "onRevoke": "delete_if_no_purpose_left"}, nil); err != nil {
		t.Fatal(err)
	}
	if last["cmpWithdrawal"] != "erase" || last["onRevoke"] != "delete_if_no_purpose_left" || last["propertyId"] != "p1" {
		t.Fatalf("write sent %v", last)
	}
	// an unset option is sent as its default, so a plan without it never leaves a stale value
	if _, err := d.write(ctx, c, vals{"propertyId": "p1", "regions": []any{}}, nil); err != nil {
		t.Fatal(err)
	}
	if last["cmpWithdrawal"] != "revoke" || last["onRevoke"] != "keep" {
		t.Fatalf("defaults not sent: %v", last)
	}
	got, err := d.read(ctx, c, vals{"propertyId": "p1"})
	if err != nil || got["cmpWithdrawal"] != "erase" || got["onRevoke"] != "strip_purpose" {
		t.Fatalf("read %v %v", got, err)
	}
	if err := d.del(ctx, c, vals{"propertyId": "p1"}); err != nil {
		t.Fatal(err)
	}
	if last["cmpWithdrawal"] != "revoke" || last["onRevoke"] != "keep" {
		t.Fatalf("destroy must reset the options: %v", last)
	}
}

// A property managed only through the two options (regions = "[]") is present, not gone; with no
// regions and both options at their defaults nothing is managed and it reads as absent.
func TestConsentSettingsReadWithoutRegions(t *testing.T) {
	body := map[string]any{"regions": []any{}, "cmpWithdrawal": "erase"}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(body)
	}))
	t.Cleanup(srv.Close)
	c := &Client{BaseURL: srv.URL, Token: "tok", Org: "o1"}
	d := newConsentSettingsResource().(*docResource)
	got, err := d.read(context.Background(), c, vals{"propertyId": "p1"})
	if err != nil || got == nil || got["cmpWithdrawal"] != "erase" || got["onRevoke"] != "keep" {
		t.Fatalf("options-only property read %v %v", got, err)
	}
	body = map[string]any{"regions": []any{}}
	got, err = d.read(context.Background(), c, vals{"propertyId": "p1"})
	if err != nil || got != nil {
		t.Fatalf("defaults with no regions must read as absent: %v %v", got, err)
	}
}

// CS-18: notice versions read back sorted by effective time, then version, in the input shape.
func TestConsentNoticesSorted(t *testing.T) {
	got := consentNotices([]any{
		map[string]any{"version": "v2", "effectiveAt": "2027-01-01T00:00:00.000Z", "material": true, "graceDays": float64(30), "textHash": nil, "extra": 1},
		map[string]any{"version": "v1", "effectiveAt": "2026-01-01T00:00:00.000Z", "material": false, "graceDays": float64(0), "textHash": nil},
	})
	if len(got) != 2 || sv(got[0].(map[string]any), "version") != "v1" {
		t.Fatalf("sorted by effective time: %v", got)
	}
	if _, has := got[1].(map[string]any)["extra"]; has {
		t.Fatal("unknown members are not kept")
	}
}
