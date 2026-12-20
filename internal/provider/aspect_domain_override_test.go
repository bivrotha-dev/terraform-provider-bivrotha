package provider

import (
	"context"
	"testing"
)

func TestAspectDomainOverrideResourceLifecycle(t *testing.T) {
	row := `{"domain":"risk_fraud","disabled":false,"purposes":["security","analytics","personalization_site"],"personalization":true,"updatedAt":"2026-12-20T00:00:00.000Z"}`
	c, got := stubAPI(t, map[string]string{
		"PUT /api/v1/aspects/domains/risk_fraud/override":    row,
		"DELETE /api/v1/aspects/domains/risk_fraud/override": ``,
		"GET /api/v1/aspects/domains": `{"items":[` +
			`{"domain":"risk_fraud","scope":"x","aspects":99,"disabled":false,"restricted":true,"override":{"disabled":false,"purposes":["security","analytics","personalization_site"],"personalization":true,"updatedAt":"2026-12-20T00:00:00.000Z"}},` +
			`{"domain":"trust_safety","scope":"x","aspects":44,"disabled":false,"restricted":true,"override":null}]}`,
	})
	r := newAspectDomainOverrideResource().(*docResource)
	ctx := context.Background()
	v := vals{
		"domain": "risk_fraud", "purposes": []any{"security", "analytics", "personalization_site"},
		"personalization": true,
	}
	out, err := r.write(ctx, c, v, nil)
	if err != nil || out["updatedAt"] == nil || r.idOf(v, out) != "risk_fraud" {
		t.Fatalf("write %v %v", out, err)
	}
	b := (*got)[0].body.(map[string]any)
	if b["personalization"] != true || b["disabled"] != false || len(b["purposes"].([]any)) != 3 {
		t.Fatalf("body %v", b)
	}
	live, err := r.read(ctx, c, r.fromID("risk_fraud"))
	if err != nil || live["personalization"] != true || live["domain"] != "risk_fraud" {
		t.Fatalf("read %v %v", live, err)
	}
	if none, err := r.read(ctx, c, vals{"domain": "trust_safety"}); none != nil || err != nil {
		t.Fatalf("a domain with no setting must read as gone: %v %v", none, err)
	}
	if none, err := r.read(ctx, c, vals{"domain": "nope"}); none != nil || err != nil {
		t.Fatalf("an unknown domain must read as gone: %v %v", none, err)
	}
	_ = r.del(ctx, c, v)
	if d := (*got)[len(*got)-1]; d.method != "DELETE" || d.path != "/api/v1/aspects/domains/risk_fraud/override" {
		t.Fatalf("delete %v", d)
	}
}
