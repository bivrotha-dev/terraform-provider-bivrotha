package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestPropertyWriteProofPatchesBothSettings(t *testing.T) {
	var patches []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/properties/p1" {
			t.Errorf("path %s", r.URL.Path)
		}
		if r.Method == http.MethodPatch {
			var b map[string]any
			_ = json.NewDecoder(r.Body).Decode(&b)
			patches = append(patches, b)
			_, _ = w.Write([]byte(`{}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":"p1","writeProof":"monitor","pixelWithoutOrigin":true}`))
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, Org: "o1"}
	r := newPropertyWriteProofResource().(*docResource)
	ctx := context.Background()

	got, err := r.read(ctx, c, vals{"propertyId": "p1"})
	if err != nil || got["writeProof"] != "monitor" || got["pixelWithoutOrigin"] != true {
		t.Fatalf("read: %v %v", got, err)
	}
	if _, err := r.write(ctx, c, vals{"propertyId": "p1", "writeProof": "visitor_token", "pixelWithoutOrigin": false}, nil); err != nil {
		t.Fatal(err)
	}
	if err := r.del(ctx, c, vals{"propertyId": "p1"}); err != nil {
		t.Fatal(err)
	}
	want := []map[string]any{
		{"orgId": "o1", "writeProof": "visitor_token", "pixelWithoutOrigin": false},
		{"orgId": "o1", "writeProof": "origin", "pixelWithoutOrigin": false},
	}
	if !reflect.DeepEqual(patches, want) {
		t.Fatalf("patches: %v", patches)
	}
}
