package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// DX-68: a provider write is the apply itself, so the server must not mark the resource as edited
// outside config; a read sends nothing.
func TestClientMarksWritesAsApplies(t *testing.T) {
	var got []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = append(got, r.Method+"="+r.Header.Get("x-config-apply"))
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL}
	_ = c.Do(context.Background(), http.MethodGet, "x", nil, nil, nil)
	_ = c.Do(context.Background(), http.MethodPut, "x", nil, vals{}, nil)
	_ = c.Do(context.Background(), http.MethodDelete, "x", nil, nil, nil)
	if want := []string{"GET=", "PUT=terraform", "DELETE=terraform"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
