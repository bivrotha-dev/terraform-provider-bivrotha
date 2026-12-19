package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// CS-63: the vault key is saved with its sealed-on-arrival credential, read back without it, and
// destroy revokes it.
func TestVaultKey(t *testing.T) {
	var method, path string
	var last map[string]any
	status := "active"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.Path
		if r.Method == http.MethodPut {
			last = map[string]any{}
			_ = json.NewDecoder(r.Body).Decode(&last)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": status, "generation": 3, "keyRef": "k1", "wrapUrl": "https://k/w", "unwrapUrl": "https://k/u"})
	}))
	t.Cleanup(srv.Close)
	c := &Client{BaseURL: srv.URL, Token: "tok", Org: "o1"}
	d := newVaultKeyResource().(*docResource)
	ctx := context.Background()

	v := vals{"wrapUrl": "https://k/w", "unwrapUrl": "https://k/u", "credential": "tok_abcdef0123456789"}
	if _, err := d.write(ctx, c, v, nil); err != nil {
		t.Fatal(err)
	}
	if method != http.MethodPut || path != "/api/v1/security/vault-key" || last["orgId"] != "o1" || last["credential"] != "tok_abcdef0123456789" {
		t.Fatalf("write sent %s %s %v", method, path, last)
	}
	if _, has := last["keyRef"]; has {
		t.Fatalf("an unset key_ref must not be sent: %v", last)
	}
	got, err := d.read(ctx, c, nil)
	if err != nil || got["status"] != "active" || got["generation"] != "3" {
		t.Fatalf("read %v %v", got, err)
	}
	if _, has := got["credential"]; has {
		t.Fatalf("the credential must never come back: %v", got)
	}
	if err := d.del(ctx, c, nil); err != nil || method != http.MethodDelete {
		t.Fatalf("destroy sent %s (%v)", method, err)
	}
	status = "none" // an org without a key is gone from state
	if got, err := d.read(ctx, c, nil); err != nil || got != nil {
		t.Fatalf("a missing key must read as gone: %v %v", got, err)
	}
}
