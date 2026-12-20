package provider

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// The identity rules resource takes the cluster cap and, with property_id, one property's own rules (EV-80, EV-83).
func TestIdentityRulesPerProperty(t *testing.T) {
	var calls []string
	var inherited bool
	var posted string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		calls = append(calls, r.Method+" "+r.URL.Path+"?"+r.URL.Query().Encode())
		if r.Method == http.MethodPost {
			posted = string(b)
		}
		if r.Method == http.MethodGet {
			_, _ = io.WriteString(w, `{"rules":{"version":2,"priority":["account_id"],"limits":{},"sharedDeviceWeight":0.5,"clusterCap":200},"scope":"property","inherited":`+map[bool]string{true: "true", false: "false"}[inherited]+`}`)
			return
		}
		_, _ = io.WriteString(w, `{}`)
	}))
	t.Cleanup(srv.Close)
	c := &Client{BaseURL: srv.URL, Org: "o"}
	r := newIdentityRulesResource().(*docResource)
	ctx := context.Background()
	prop := "0b9f3c1e-5d2a-4a57-9a43-1c6f0e8d7b21"
	v := vals{"priority": []any{"account_id"}, "propertyId": prop}

	if r.id(v) != prop || r.id(vals{}) != "identity_rules" {
		t.Fatalf("ids: %q %q", r.id(v), r.id(vals{}))
	}
	if s := r.fromID(prop); s["propertyId"] != prop || r.fromID("identity_rules") != nil {
		t.Fatalf("import seeds: %v", s)
	}
	if _, err := r.write(ctx, c, v, nil); err != nil {
		t.Fatal(err)
	}
	if want := `{"limits":{},"priority":["account_id"]}`; posted != want {
		t.Fatalf("body %s", posted)
	}
	if _, err := r.write(ctx, c, vals{"priority": []any{"account_id"}, "clusterCap": 200.0, "propertyId": prop}, nil); err == nil {
		t.Fatal("a property's own rules take no cluster_cap")
	}
	row, err := r.read(ctx, c, v)
	if err != nil || row["clusterCap"] != 200.0 {
		t.Fatalf("read %v %v", row, err)
	}
	inherited = true // the override was removed outside Terraform
	if row, err := r.read(ctx, c, v); err != nil || row != nil {
		t.Fatalf("a property that inherits again is gone: %v %v", row, err)
	}
	if err := r.del(ctx, c, v); err != nil {
		t.Fatal(err)
	}
	if err := r.del(ctx, c, vals{}); err != nil { // the org's rules are never deleted
		t.Fatal(err)
	}
	want := []string{
		"POST /api/v1/identity/rules?propertyId=" + prop,
		"GET /api/v1/identity/rules?propertyId=" + prop,
		"GET /api/v1/identity/rules?propertyId=" + prop,
		"DELETE /api/v1/identity/rules?propertyId=" + prop,
	}
	if len(calls) != len(want) {
		t.Fatalf("calls %v", calls)
	}
	for i := range want {
		if calls[i] != want[i] {
			t.Fatalf("call %d: %s, want %s", i, calls[i], want[i])
		}
	}
}
