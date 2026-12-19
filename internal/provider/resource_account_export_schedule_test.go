package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

const scheduleJSON = `{"id":"x1","status":"queued","scope":"config","tables":["properties"],"since":null,
	"connectionId":"c1","prefix":"bk","schedule":{"intervalSeconds":86400,"nextRunAt":"2026-12-20T10:00:00.000Z","active":true}}`

func TestAccountExportScheduleCreateReadDelete(t *testing.T) {
	c, got := stubAPI(t, map[string]string{
		"POST /api/v1/account/exports":      scheduleJSON,
		"GET /api/v1/account/exports/x1":    scheduleJSON,
		"DELETE /api/v1/account/exports/x1": scheduleJSON,
	})
	r := newAccountExportScheduleResource().(*docResource)
	ctx := context.Background()
	row, err := r.write(ctx, c, vals{"scope": "config", "connectionId": "c1", "prefix": "bk", "tables": []any{"properties"},
		"intervalSeconds": 86400.0, "since": ""}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := vals{"scope": "config", "connectionId": "c1", "prefix": "bk", "tables": []any{"properties"},
		"schedule": vals{"intervalSeconds": 86400.0}}
	if !reflect.DeepEqual((*got)[0].body, map[string]any(want)) && !jsonEqual((*got)[0].body, want) {
		t.Fatalf("posted %v", (*got)[0].body)
	}
	if row["id"] != "x1" || row["intervalSeconds"] != 86400.0 || row["nextRunAt"] == nil {
		t.Fatalf("row %v", row)
	}
	live, err := r.read(ctx, c, vals{"$id": "x1"})
	if err != nil || live["connectionId"] != "c1" {
		t.Fatalf("read: %v %v", live, err)
	}
	if err := r.del(ctx, c, vals{"$id": "x1"}); err != nil {
		t.Fatal(err)
	}
}

func TestAccountExportScheduleIsGoneWhenStoppedOrMissing(t *testing.T) {
	stopped := `{"id":"x1","schedule":{"intervalSeconds":3600,"nextRunAt":"x","active":false}}`
	c, _ := stubAPI(t, map[string]string{"GET /api/v1/account/exports/x1": stopped})
	r := newAccountExportScheduleResource().(*docResource)
	if row, err := r.read(context.Background(), c, vals{"$id": "x1"}); row != nil || err != nil {
		t.Fatalf("stopped schedule: %v %v", row, err)
	}
	if row, err := r.read(context.Background(), c, vals{"$id": "gone"}); row != nil || err != nil {
		t.Fatalf("missing schedule: %v %v", row, err)
	}
	// a single run (no schedule) is not a schedule either
	c, _ = stubAPI(t, map[string]string{"GET /api/v1/account/exports/x2": `{"id":"x2","schedule":null}`})
	if row, _ := r.read(context.Background(), c, vals{"$id": "x2"}); row != nil {
		t.Fatalf("single run: %v", row)
	}
}

func TestAccountExportScheduleDeleteToleratesAnEndedSchedule(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"error":"conflict"}`, http.StatusConflict)
	}))
	defer srv.Close()
	r := newAccountExportScheduleResource().(*docResource)
	if err := r.del(context.Background(), &Client{BaseURL: srv.URL, Org: "o"}, vals{"$id": "x1"}); err != nil {
		t.Fatalf("409 on destroy: %v", err)
	}
}
