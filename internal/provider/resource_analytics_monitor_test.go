package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

func monitorResource(t *testing.T) *docResource {
	t.Helper()
	r, ok := newAnalyticsMonitorResource().(*docResource)
	if !ok {
		t.Fatal("not a docResource")
	}
	return r
}

func TestAnalyticsMonitorSendsOnlyTheSettingsOfItsMetric(t *testing.T) {
	var got []map[string]any
	var methods []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		got = append(got, b)
		methods = append(methods, r.Method+" "+r.URL.Path)
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "m1"})
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, Org: "o1"}
	res := monitorResource(t)
	chans := []any{map[string]any{"kind": "email", "to": "a@b.co"}}

	// a metric monitor: params, no event settings, even when the defaults of the schema are present
	_, err := res.write(context.Background(), c, vals{
		"name": "home", "metric": "rec_fallback_share", "channels": chans,
		"params": map[string]any{"slot": "home", "threshold": 0.5},
		"rule":   "both", "factor": 2.0, "windowHours": 1.0, "minBaseline": 5.0, "paused": false,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"orgId": "o1", "name": "home", "metric": "rec_fallback_share", "channels": chans,
		"params": map[string]any{"slot": "home", "threshold": 0.5},
	}
	if !reflect.DeepEqual(got[0], want) || methods[0] != "POST /api/v1/analytics/monitors" {
		t.Fatalf("create sent %s %v", methods[0], got[0])
	}

	// an event monitor keeps its event settings; a paused one is paused after creation
	_, err = res.write(context.Background(), c, vals{
		"name": "buys", "metric": "event_volume", "event": "purchase", "rule": "both", "factor": 2.0,
		"channels": chans, "paused": true,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got[1]["event"] != "purchase" || got[1]["factor"] != 2.0 || got[1]["params"] != nil {
		t.Fatalf("event monitor sent %v", got[1])
	}
	if methods[2] != "PATCH /api/v1/analytics/monitors/m1" || got[2]["paused"] != true {
		t.Fatalf("pause sent %s %v", methods[2], got[2])
	}

	// an update is a PATCH by id and carries the metric and paused
	_, err = res.write(context.Background(), c, vals{
		"$id": "m1", "name": "home", "metric": "catalog_stale", "channels": chans,
		"params": map[string]any{"catalog": "shop", "minutes": 60.0}, "paused": false,
	}, vals{"name": "home"})
	if err != nil {
		t.Fatal(err)
	}
	if methods[3] != "PATCH /api/v1/analytics/monitors/m1" || got[3]["metric"] != "catalog_stale" || got[3]["paused"] != false {
		t.Fatalf("update sent %s %v", methods[3], got[3])
	}
}
