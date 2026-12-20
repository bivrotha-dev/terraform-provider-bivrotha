package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// AJ-29: the attachment of an audience goes to the binding route (an existing destination) or the
// audience route (a webhook), is paused in place with PATCH, and its id is "<destination>/<binding>".
func TestAudienceDestinationResource(t *testing.T) {
	type call struct {
		method, path string
		body         map[string]any
	}
	var calls []call
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := call{method: r.Method, path: r.URL.Path}
		if r.Body != nil {
			_ = json.NewDecoder(r.Body).Decode(&c.body)
		}
		calls = append(calls, c)
		row := map[string]any{
			"id": "b1", "destinationId": "d1", "audienceId": "a1", "enabled": c.body["enabled"] != false,
			"status": map[string]any{"state": "syncing"},
		}
		if r.URL.Path == "/api/v1/audiences/a1/destinations" {
			row["destinationId"], row["secret"], row["url"] = "d9", "whsec_x", "https://h.test/x"
		}
		if c.body["enabled"] == false {
			row["status"] = map[string]any{"state": "disabled"}
		}
		_ = json.NewEncoder(w).Encode(row)
	}))
	t.Cleanup(srv.Close)
	c := &Client{BaseURL: srv.URL, Token: "tok", Org: "o1"}
	d := newAudienceDestinationResource().(*docResource)
	ctx := context.Background()

	// an existing destination: POST /destinations/{id}/bindings
	v := vals{"audienceId": "a1", "destinationId": "d1", "config": map[string]any{"list_id": "5"}, "sync": true}
	row, err := d.write(ctx, c, v, nil)
	if err != nil || row["state"] != "syncing" {
		t.Fatalf("create %v %v", row, err)
	}
	if last := calls[len(calls)-1]; last.method != http.MethodPost || last.path != "/api/v1/destinations/d1/bindings" ||
		last.body["audienceId"] != "a1" {
		t.Fatalf("binding create sent %+v", last)
	}
	if id := d.idOf(v, row); id != "d1/b1" {
		t.Fatalf("the id is destination/binding: %q", id)
	}

	// a webhook: POST /audiences/{id}/destinations, the secret and the destination come back
	w := vals{"audienceId": "a1", "url": "https://h.test/x", "events": []any{"audience_entered"}}
	row, err = d.write(ctx, c, w, nil)
	if err != nil || row["secret"] != "whsec_x" || d.idOf(w, row) != "d9/b1" {
		t.Fatalf("webhook %v %v id %q", row, err, d.idOf(w, row))
	}
	if last := calls[len(calls)-1]; last.path != "/api/v1/audiences/a1/destinations" || last.body["type"] != "webhook" {
		t.Fatalf("webhook create sent %+v", last)
	}

	// exactly one of destination_id and url
	if _, err := d.write(ctx, c, vals{"audienceId": "a1"}, nil); err == nil {
		t.Fatal("neither destination_id nor url must be refused")
	}
	if _, err := d.write(ctx, c, vals{"audienceId": "a1", "destinationId": "d1", "url": "https://h"}, nil); err == nil {
		t.Fatal("both destination_id and url must be refused")
	}

	// pausing is an update in place and keeps the secret shown at create
	row, err = d.write(ctx, c, vals{"audienceId": "a1", "enabled": false}, vals{"$id": "d9/b1", "secret": "whsec_x"})
	if err != nil || row["state"] != "disabled" || row["secret"] != "whsec_x" {
		t.Fatalf("pause %v %v", row, err)
	}
	if last := calls[len(calls)-1]; last.method != http.MethodPatch || last.path != "/api/v1/destinations/d9/bindings/b1" || last.body["enabled"] != false {
		t.Fatalf("pause sent %+v", last)
	}

	// read maps the status to `state`; delete of a webhook goes through the audience route
	row, err = d.read(ctx, c, vals{"destinationId": "d1", "id": "b1"})
	if err != nil || row["state"] != "syncing" || row["audienceId"] != "a1" {
		t.Fatalf("read %v %v", row, err)
	}
	if err := d.del(ctx, c, vals{"destinationId": "d9", "id": "b1", "audienceId": "a1", "url": "https://h.test/x"}); err != nil {
		t.Fatal(err)
	}
	if last := calls[len(calls)-1]; last.method != http.MethodDelete || last.path != "/api/v1/audiences/a1/destinations/b1" {
		t.Fatalf("webhook delete sent %+v", last)
	}
	if err := d.del(ctx, c, vals{"destinationId": "d1", "id": "b1", "audienceId": "a1"}); err != nil {
		t.Fatal(err)
	}
	if last := calls[len(calls)-1]; last.path != "/api/v1/destinations/d1/bindings/b1" {
		t.Fatalf("binding delete sent %+v", last)
	}
}
