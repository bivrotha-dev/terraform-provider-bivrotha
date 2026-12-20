package provider

import (
	"context"
	"testing"
)

const drainJSON = `{"id":"d1","name":"intake","kind":"https","stream":"requests","config":{"url":"https://logs.example.com/in"},
	"secretKeys":["token"],"signingSecret":"s3cr3t","enabled":true,"failures":0}`

func TestLogDrainCreateUpdateDelete(t *testing.T) {
	c, got := stubAPI(t, map[string]string{
		"POST /api/v1/log-drains":      drainJSON,
		"PATCH /api/v1/log-drains/d1":  drainJSON,
		"GET /api/v1/log-drains":       "[" + drainJSON + "]",
		"DELETE /api/v1/log-drains/d1": `{"id":"d1"}`,
	})
	r := newLogDrainResource().(*docResource)
	ctx := context.Background()
	row, err := r.write(ctx, c, vals{"name": "intake", "kind": "https", "stream": "requests",
		"config": vals{"url": "https://logs.example.com/in"}, "secrets": vals{"token": "t"}, "enabled": true}, nil)
	if err != nil || row["id"] != "d1" || row["signingSecret"] != "s3cr3t" {
		t.Fatalf("create: %v %v", row, err)
	}
	if len(*got) != 1 || (*got)[0].method != "POST" {
		t.Fatalf("calls %v", *got)
	}
	// an in-place change is a PATCH of the id, and secrets are sent only when set
	if _, err := r.write(ctx, c, vals{"name": "intake2", "config": vals{"url": "https://logs.example.com/in"}, "enabled": false},
		vals{"$id": "d1"}); err != nil {
		t.Fatal(err)
	}
	last := (*got)[len(*got)-1]
	if last.method != "PATCH" || last.path != "/api/v1/log-drains/d1" {
		t.Fatalf("update call %+v", last)
	}
	if b, _ := last.body.(map[string]any); b["secrets"] != nil || b["enabled"] != false || b["name"] != "intake2" {
		t.Fatalf("update body %v", last.body)
	}
	live, err := r.read(ctx, c, vals{"$id": "d1"})
	if err != nil || live["name"] != "intake" {
		t.Fatalf("read: %v %v", live, err)
	}
	if err := r.del(ctx, c, vals{"$id": "d1"}); err != nil {
		t.Fatal(err)
	}
}
