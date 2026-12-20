package provider

import (
	"reflect"
	"testing"
)

func TestMonitorBodyTarget(t *testing.T) {
	c := &Client{Org: "o1"}
	src := monitorBody(c, vals{"name": "n", "sourceId": "s1", "rule": "silent", "silentMinutes": 10.0}, nil)
	if !reflect.DeepEqual(src["target"], vals{"type": "source", "sourceId": "s1"}) || src["silentMinutes"] != 10.0 || src["orgId"] != "o1" {
		t.Fatalf("source target: %v", src)
	}
	key := monitorBody(c, vals{"name": "n", "keyId": "k1"}, nil)
	if !reflect.DeepEqual(key["target"], vals{"type": "key", "keyId": "k1"}) {
		t.Fatalf("key target: %v", key)
	}
	ev := monitorBody(c, vals{"name": "n", "event": "signup"}, nil)
	if !reflect.DeepEqual(ev["target"], vals{"type": "event", "event": "signup"}) {
		t.Fatalf("event target: %v", ev)
	}
	if _, ok := ev["silentMinutes"]; ok {
		t.Fatalf("an unset silentMinutes is not sent on create: %v", ev)
	}
}

func TestMonitorBodyClearsRemovedFields(t *testing.T) {
	c := &Client{Org: "o1"}
	prior := vals{"propertyId": "p1", "activeHours": map[string]any{"fromHour": 8.0, "toHour": 18.0}}
	body := monitorBody(c, vals{"name": "n", "event": "signup"}, prior)
	for _, k := range []string{"propertyId", "activeHours"} {
		if x, ok := body[k]; !ok || x != nil {
			t.Fatalf("%s must be sent as null on update when removed, got %v", k, body[k])
		}
	}
}

func TestMonitorBodyMetric(t *testing.T) {
	c := &Client{Org: "o1"}
	params := map[string]any{"slot": "home", "threshold": 0.5}
	rec := monitorBody(c, vals{"name": "n", "metric": "rec_fallback_share", "params": params, "rule": "both", "factor": 2.0, "event": "x", "keyId": "k1", "silentMinutes": 15.0}, nil)
	if rec["metric"] != "rec_fallback_share" || !reflect.DeepEqual(rec["params"], params) || !reflect.DeepEqual(rec["target"], vals{"type": "key", "keyId": "k1"}) || rec["silentMinutes"] != 15.0 {
		t.Fatalf("metric monitor: %v", rec)
	}
	for _, k := range []string{"rule", "factor", "windowMinutes", "minBaseline", "propertyId"} {
		if _, ok := rec[k]; ok {
			t.Fatalf("a metric monitor sends no %s: %v", k, rec)
		}
	}
	ev := monitorBody(c, vals{"name": "n", "metric": "event_volume", "event": "signup", "rule": "both"}, nil)
	if _, ok := ev["metric"]; ok || ev["rule"] != "both" {
		t.Fatalf("an event monitor created without metric keeps the old shape: %v", ev)
	}
	if _, ok := ev["params"]; ok {
		t.Fatalf("an event monitor sends no params: %v", ev)
	}
	up := monitorBody(c, vals{"name": "n", "event": "signup", "paused": true}, vals{"id": "m"})
	if up["paused"] != true {
		t.Fatalf("paused goes on update: %v", up)
	}
}

func TestMonitorBodyReportAndDrop(t *testing.T) {
	c := &Client{Org: "o1"}
	src := map[string]any{"kind": "report", "reportId": "r1", "value": "total"}
	rep := monitorBody(c, vals{"name": "n", "metric": "report_value", "source": src, "rule": "drop", "dropFactor": 0.4, "baseline": "same_hour_weekday", "notifyRecovery": false, "windowMinutes": 1440.0}, nil)
	if rep["metric"] != "report_value" || !reflect.DeepEqual(rep["source"], src) || rep["dropFactor"] != 0.4 || rep["baseline"] != "same_hour_weekday" || rep["notifyRecovery"] != false {
		t.Fatalf("report monitor: %v", rep)
	}
	if _, ok := rep["target"]; ok {
		t.Fatalf("a report monitor has no target: %v", rep)
	}
	if _, ok := rep["params"]; ok {
		t.Fatalf("a report monitor sends no params: %v", rep)
	}
	filters := []any{map[string]any{"dim": "country", "op": "eq", "value": "DE"}}
	ev := monitorBody(c, vals{"name": "n", "event": "signup", "rule": "any", "filters": filters}, nil)
	if !reflect.DeepEqual(ev["filters"], filters) || !reflect.DeepEqual(ev["target"], vals{"type": "event", "event": "signup"}) {
		t.Fatalf("event monitor with filters: %v", ev)
	}
	up := monitorBody(c, vals{"name": "n", "event": "signup", "rule": "drop"}, vals{"filters": filters, "dropFactor": 0.5})
	if x, ok := up["dropFactor"]; !ok || x != nil {
		t.Fatalf("a removed drop_factor is sent as null: %v", up)
	}
	if f, ok := up["filters"].([]any); !ok || len(f) != 0 {
		t.Fatalf("removed filters are sent as an empty list: %v", up)
	}
}
