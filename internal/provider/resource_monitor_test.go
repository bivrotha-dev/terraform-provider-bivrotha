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
