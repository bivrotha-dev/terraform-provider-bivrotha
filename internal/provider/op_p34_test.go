package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// tokenAPI fakes the service-account token routes with their real shapes (OP-31, OP-100).
type tokenAPI struct {
	mu      sync.Mutex
	tokens  map[string]map[string]any
	expires string
	posted  []map[string]any
}

func newTokenAPI(t *testing.T) (*tokenAPI, *Client) {
	f := &tokenAPI{tokens: map[string]map[string]any{}, expires: time.Now().Add(90 * 24 * time.Hour).UTC().Format(time.RFC3339)}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return f, &Client{BaseURL: srv.URL, Token: "tok", Org: org}
}

func (f *tokenAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p := strings.TrimPrefix(r.URL.Path, "/api/v1/")
	var b map[string]any
	_ = json.NewDecoder(r.Body).Decode(&b)
	reply := func(v any) { _ = json.NewEncoder(w).Encode(v) }
	const base = "service-accounts/sa1/tokens"
	switch {
	case p == base && r.Method == http.MethodPost:
		f.posted = append(f.posted, b)
		row := map[string]any{"id": "tok1", "name": b["name"], "scopes": b["scopes"], "readOnly": b["readOnly"],
			"allowedIps": b["allowedIps"], "expiresAt": f.expires}
		f.tokens["tok1"] = row
		w.WriteHeader(201)
		out := map[string]any{"token": "bvpat_secret"}
		for k, v := range row {
			out[k] = v
		}
		reply(out)
	case p == base && r.Method == http.MethodGet:
		rows := []any{}
		for _, row := range f.tokens {
			rows = append(rows, row)
		}
		reply(rows)
	case strings.HasPrefix(p, base+"/") && r.Method == http.MethodDelete:
		delete(f.tokens, strings.TrimPrefix(p, base+"/"))
		w.WriteHeader(204)
	default:
		w.WriteHeader(404)
	}
}

func TestServiceAccountTokenResource(t *testing.T) {
	f, c := newTokenAPI(t)
	d := docCRUD(t, c, newServiceAccountTokenResource())
	st := docCreate(t, d, map[string]any{
		"service_account_id": "sa1", "name": "deploy", "expires_in_days": float64(90),
		"scopes": []any{"keys:read"}, "read_only": true, "allowed_ips": []any{"203.0.113.0/24"},
	})
	a := attrs(t, st)
	if a["id"] != "sa1/tok1" || a["token"] != "bvpat_secret" || a["expires_at"] != f.expires {
		t.Fatalf("create: %v", a)
	}
	body := f.posted[0]
	if ips, _ := body["allowedIps"].([]any); len(ips) != 1 || ips[0] != "203.0.113.0/24" || body["readOnly"] != true {
		t.Fatalf("allowed_ips and read_only must reach the API: %v", body)
	}
	// a refresh keeps the secret the API no longer shows
	st2, ok := docRead(t, d, st)
	if !ok || attrs(t, st2)["token"] != "bvpat_secret" {
		t.Fatalf("read lost the token: %v", attrs(t, st2))
	}
	// rotate_before_days changes in place and keeps the token
	up := resource.UpdateResponse{State: st}
	d.Update(context.Background(), resource.UpdateRequest{
		Plan: rawPlan(t, d, map[string]any{"service_account_id": "sa1", "name": "deploy", "expires_in_days": float64(90),
			"scopes": []any{"keys:read"}, "read_only": true, "allowed_ips": []any{"203.0.113.0/24"},
			"rotate_before_days": float64(14), "token": "bvpat_secret", "expires_at": f.expires}),
		State: st,
	}, &up)
	if up.Diagnostics.HasError() || attrs(t, up.State)["token"] != "bvpat_secret" || len(f.posted) != 1 {
		t.Fatalf("update: %v %v", up.Diagnostics, attrs(t, up.State))
	}
	// 100 days left of 90: not due
	if _, ok := docRead(t, d, up.State); !ok {
		t.Fatal("a token far from expiry must stay")
	}
	// within 14 days: the state drops it so the plan mints a replacement
	f.tokens["tok1"]["expiresAt"] = time.Now().Add(10 * 24 * time.Hour).UTC().Format(time.RFC3339)
	if _, ok := docRead(t, d, up.State); ok {
		t.Fatal("a token inside rotate_before_days must leave the state")
	}
	del := resource.DeleteResponse{State: up.State}
	d.Delete(context.Background(), resource.DeleteRequest{State: up.State}, &del)
	if len(f.tokens) != 0 {
		t.Fatalf("not revoked: %v %v", f.tokens, del.Diagnostics)
	}
}

func TestRotationDue(t *testing.T) {
	now := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)
	in := func(days int) vals { return vals{"expiresAt": now.AddDate(0, 0, days).Format(time.RFC3339)} }
	for _, tc := range []struct {
		name string
		v    vals
		row  vals
		want bool
	}{
		{"unset", vals{}, in(1), false},
		{"zero", vals{"rotateBeforeDays": float64(0)}, in(1), false},
		{"far", vals{"rotateBeforeDays": float64(14)}, in(30), false},
		{"on the day", vals{"rotateBeforeDays": float64(14)}, in(14), true},
		{"near", vals{"rotateBeforeDays": float64(14)}, in(3), true},
		{"expired", vals{"rotateBeforeDays": float64(14)}, in(-1), true},
		{"no date", vals{"rotateBeforeDays": float64(14)}, vals{}, false},
	} {
		if got := rotationDue(tc.v, tc.row, now); got != tc.want {
			t.Errorf("%s: got %v", tc.name, got)
		}
	}
}
