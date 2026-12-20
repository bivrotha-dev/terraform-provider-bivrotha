package provider

import (
	"context"
	"testing"
)

const pullJSON = `{"id":"p1","propertyId":"pr1","kind":"vendor_api","connector":"acme","name":"history",
	"scheduleMinutes":60,"purposes":["PURPOSE_ANALYTICS"],"enabled":true,"status":"pending",
	"nextRunAt":"2026-12-20T10:00:00.000Z","lastError":null}`

func TestPullSourceCreateUpdateReadDelete(t *testing.T) {
	c, got := stubAPI(t, map[string]string{
		"POST /api/v1/sources/pulls":      pullJSON,
		"GET /api/v1/sources/pulls/p1":    pullJSON,
		"PATCH /api/v1/sources/pulls/p1":  pullJSON,
		"DELETE /api/v1/sources/pulls/p1": `{"id":"p1"}`,
	})
	r := newPullSourceResource().(*docResource)
	ctx := context.Background()
	row, err := r.write(ctx, c, vals{"propertyId": "pr1", "kind": "vendor_api", "connector": "acme", "name": "history",
		"scheduleMinutes": 60.0, "secret": "rk_live_x", "since": "", "enabled": true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := (*got)[0].body.(map[string]any)
	if body["secret"] != "rk_live_x" || body["orgId"] != "o" || body["connector"] != "acme" {
		t.Fatalf("posted %v", body)
	}
	if _, has := body["since"]; has {
		t.Fatalf("an empty since was sent: %v", body)
	}
	if row["id"] != "p1" || row["status"] != "pending" || row["nextRunAt"] == nil {
		t.Fatalf("row %v", row)
	}
	if _, err := r.write(ctx, c, vals{"$id": "p1", "name": "history", "scheduleMinutes": 120.0, "enabled": false}, vals{"$id": "p1"}); err != nil {
		t.Fatal(err)
	}
	patch, _ := (*got)[1].body.(map[string]any)
	if (*got)[1].method != "PATCH" || patch["scheduleMinutes"] != 120.0 || patch["enabled"] != false {
		t.Fatalf("patched %v", (*got)[1])
	}
	live, err := r.read(ctx, c, vals{"$id": "p1"})
	if err != nil || live["name"] != "history" {
		t.Fatalf("read: %v %v", live, err)
	}
	if err := r.del(ctx, c, vals{"$id": "p1"}); err != nil {
		t.Fatal(err)
	}
	gone, err := r.read(ctx, c, vals{"$id": "missing"})
	if gone != nil || err != nil {
		t.Fatalf("a missing source is gone: %v %v", gone, err)
	}
}
