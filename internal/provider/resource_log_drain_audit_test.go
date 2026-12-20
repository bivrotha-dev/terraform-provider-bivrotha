package provider

import (
	"context"
	"testing"
)

// OP-99: the continuous audit stream is a log drain of stream audit; no separate resource exists.
func TestLogDrainAuditStreamCreate(t *testing.T) {
	c, got := stubAPI(t, map[string]string{
		"POST /api/v1/log-drains": `{"id":"d9","name":"siem","kind":"https","stream":"audit","config":{"url":"https://siem.example.com/in"},
			"secretKeys":[],"signingSecret":"s3cr3t","enabled":true,"lastSeq":41,"failures":0}`,
	})
	r := newLogDrainResource().(*docResource)
	row, err := r.write(context.Background(), c, vals{"name": "siem", "kind": "https", "stream": "audit",
		"config": vals{"url": "https://siem.example.com/in"}, "enabled": true}, nil)
	if err != nil || row["id"] != "d9" || row["signingSecret"] != "s3cr3t" {
		t.Fatalf("create: %v %v", row, err)
	}
	if b, _ := (*got)[0].body.(map[string]any); b["stream"] != "audit" || b["kind"] != "https" {
		t.Fatalf("create body %v", (*got)[0].body)
	}
}
