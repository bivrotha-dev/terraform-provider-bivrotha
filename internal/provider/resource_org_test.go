package provider

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func TestOrgContactsBodyDeclaresEveryCategory(t *testing.T) {
	got := orgContactsBody(vals{"securityContacts": []any{"sec@example.com"}})
	want := vals{"contacts": vals{
		"technical": []any{}, "billing": []any{}, "security": []any{"sec@example.com"}, "privacy": []any{},
	}, "reportingCurrency": nil} // EV-52: left out clears it
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestOrgSupportAccessIsSentAndRead(t *testing.T) {
	got := orgContactsBody(vals{"supportAccess": "never"})
	if got["supportAccess"] != "never" {
		t.Fatalf("body %v", got)
	}
	if _, ok := orgContactsBody(vals{})["supportAccess"]; ok {
		t.Fatal("an unset setting must not be sent")
	}
	if row := orgContactsRow(map[string]any{}, "allowed", "EUR"); row["supportAccess"] != "allowed" || row["reportingCurrency"] != "EUR" {
		t.Fatalf("row %v", row)
	}
}

func TestOrgPatchesTheOrgAndReadsItBack(t *testing.T) {
	var method, path string
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.Path
		if r.Method == http.MethodPatch {
			b, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(b, &body)
		}
		_, _ = w.Write([]byte(`{"id":"o1","contacts":{"technical":["oncall@example.com"],"billing":[],"security":[],"privacy":[]}}`))
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, Org: "o1", HTTP: srv.Client()}
	r := newOrgResource().(*docResource)
	row, err := r.write(context.Background(), c, vals{"technicalContacts": []any{"oncall@example.com"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if method != http.MethodPatch || path != "/api/v1/orgs/o1" {
		t.Fatalf("got %s %s", method, path)
	}
	if contacts, _ := body["contacts"].(map[string]any); len(contacts) != 4 {
		t.Fatalf("body %v", body)
	}
	if !reflect.DeepEqual(row["technicalContacts"], []any{"oncall@example.com"}) {
		t.Fatalf("row %v", row)
	}
	row, err = r.read(context.Background(), c, vals{})
	if err != nil || !reflect.DeepEqual(row["technicalContacts"], []any{"oncall@example.com"}) {
		t.Fatalf("row %v err %v", row, err)
	}
	// no org: the resource says what is missing instead of calling the API
	if _, err := r.read(context.Background(), &Client{BaseURL: srv.URL, HTTP: srv.Client()}, vals{}); err == nil {
		t.Fatal("want an error without an org")
	}
}
