package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAspectOverrideResourceLifecycle(t *testing.T) {
	c, got := stubAPI(t, map[string]string{
		"PUT /api/v1/aspects/demographics.age_band/override": `{"key":"demographics.age_band","override":{"disabled":true,"label":"Age","purposes":null,"explicitConsent":null,"updatedAt":"2026-12-18T00:00:00Z"}}`,
		"GET /api/v1/aspects/demographics.age_band":          `{"key":"demographics.age_band","override":{"disabled":true,"label":"Age","purposes":null,"explicitConsent":null,"updatedAt":"2026-12-18T00:00:00Z"}}`,
		"GET /api/v1/aspects/demographics.gender":            `{"key":"demographics.gender","override":null}`,
	})
	r := newAspectOverrideResource().(*docResource)
	ctx := context.Background()
	v := vals{"key": "demographics.age_band", "disabled": true, "label": "Age"}
	row, err := r.write(ctx, c, v, nil)
	if err != nil || row["updatedAt"] == nil || r.idOf(v, row) != "demographics.age_band" {
		t.Fatalf("write %v %v", row, err)
	}
	if b := (*got)[0].body.(map[string]any); b["disabled"] != true || b["label"] != "Age" || b["purposes"] != nil {
		t.Fatalf("body %v", b)
	}
	if live, err := r.read(ctx, c, r.fromID("demographics.age_band")); err != nil || live["label"] != "Age" || live["key"] != "demographics.age_band" {
		t.Fatalf("read %v %v", live, err)
	}
	if none, err := r.read(ctx, c, vals{"key": "demographics.gender"}); none != nil || err != nil {
		t.Fatalf("no override must read as gone: %v %v", none, err)
	}
	if gone, err := r.read(ctx, c, vals{"key": "nope.x"}); gone != nil || err != nil {
		t.Fatalf("unknown aspect must read as gone: %v %v", gone, err)
	}
	_ = r.del(ctx, c, v)
	if d := (*got)[len(*got)-1]; d.method != "DELETE" || d.path != "/api/v1/aspects/demographics.age_band/override" {
		t.Fatalf("delete %v", d)
	}
}

func TestPlanUpgradeRequiredNamesThePlan(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusPaymentRequired)
		_, _ = w.Write([]byte(`{"error":"plan_upgrade_required","message":"Upgrade to use aspect overrides.","feature":"aspect_overrides","featureName":"Aspect overrides","plan":"free","requiredPlan":"growth"}`))
	}))
	defer srv.Close()
	r := newAspectOverrideResource().(*docResource)
	_, err := r.write(context.Background(), &Client{BaseURL: srv.URL}, vals{"key": "a.b"}, nil)
	if err == nil || !strings.Contains(err.Error(), "needs the growth plan") || !strings.Contains(err.Error(), "Aspect overrides") {
		t.Fatalf("402: %v", err)
	}
}
