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

func TestAspectOverrideValueFields(t *testing.T) {
	row := `{"key":"a.cond","override":{"disabled":false,"label":null,"purposes":null,"explicitConsent":null,"halfLifeDays":1,"extraValues":["new_with_tags"],"valueAliases":{"nwt":"new_with_tags"},"inferable":false,"updatedAt":"2026-12-19T00:00:00Z"}}`
	c, got := stubAPI(t, map[string]string{
		"PUT /api/v1/aspects/a.cond/override": row,
		"GET /api/v1/aspects/a.cond":          row,
	})
	r := newAspectOverrideResource().(*docResource)
	ctx := context.Background()
	v := vals{
		"key": "a.cond", "halfLifeDays": float64(1), "extraValues": []any{"new_with_tags"},
		"valueAliases": map[string]any{"nwt": "new_with_tags"}, "inferable": false,
	}
	out, err := r.write(ctx, c, v, nil)
	if err != nil || out["halfLifeDays"] != float64(1) || out["inferable"] != false {
		t.Fatalf("write %v %v", out, err)
	}
	b := (*got)[0].body.(map[string]any)
	if b["halfLifeDays"] != float64(1) || b["inferable"] != false || b["valueAliases"].(map[string]any)["nwt"] != "new_with_tags" ||
		b["extraValues"].([]any)[0] != "new_with_tags" {
		t.Fatalf("body %v", b)
	}
	live, err := r.read(ctx, c, vals{"key": "a.cond"})
	if err != nil || live["extraValues"].([]any)[0] != "new_with_tags" || live["valueAliases"].(map[string]any)["nwt"] != "new_with_tags" {
		t.Fatalf("read %v %v", live, err)
	}
	// unset attributes go out as null: the PUT replaces the whole override
	if _, err := r.write(ctx, c, vals{"key": "a.cond"}, nil); err != nil {
		t.Fatal(err)
	}
	b = (*got)[len(*got)-1].body.(map[string]any)
	for _, k := range []string{"halfLifeDays", "extraValues", "valueAliases", "inferable"} {
		if x, ok := b[k]; !ok || x != nil {
			t.Fatalf("%s must be sent as null, got %v (present %v)", k, x, ok)
		}
	}
	// the API lower-cases alias keys, so a mixed-case key would never settle
	if _, err := r.write(ctx, c, vals{"key": "a.cond", "valueAliases": map[string]any{"NWT": "x"}}, nil); err == nil ||
		!strings.Contains(err.Error(), "lower-case") {
		t.Fatalf("upper-case alias key: %v", err)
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

func TestAspectOverrideIfMatch(t *testing.T) {
	var ifMatch []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ifMatch = append(ifMatch, r.Method+" "+r.Header.Get("If-Match"))
		if r.Header.Get("If-Match") == `"stale"` {
			w.WriteHeader(http.StatusPreconditionFailed)
			return
		}
		w.Header().Set("ETag", `"v2"`)
		_, _ = w.Write([]byte(`{"key":"a.b","override":{"disabled":true,"updatedAt":"2026-12-18T00:00:00Z"}}`))
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL}
	r := newAspectOverrideResource().(*docResource)
	ctx := context.Background()
	row, err := r.write(ctx, c, vals{"key": "a.b", "disabled": true}, nil)
	if err != nil || row["etag"] != `"v2"` {
		t.Fatalf("create etag: %v %v", row, err)
	}
	if live, _ := r.read(ctx, c, vals{"key": "a.b"}); live["etag"] != `"v2"` {
		t.Fatalf("read etag: %v", live)
	}
	if _, err := r.write(ctx, c, vals{"key": "a.b"}, vals{"key": "a.b", "etag": `"v2"`}); err != nil {
		t.Fatal(err)
	}
	_, err = r.write(ctx, c, vals{"key": "a.b"}, vals{"key": "a.b", "etag": `"stale"`})
	if err == nil || !strings.Contains(err.Error(), "412") || !strings.Contains(err.Error(), "changed since") {
		t.Fatalf("412: %v", err)
	}
	if err := r.del(ctx, c, vals{"key": "a.b", "etag": `"v2"`}); err != nil {
		t.Fatal(err)
	}
	want := []string{"PUT ", "GET ", `PUT "v2"`, `PUT "stale"`, `DELETE "v2"`}
	if strings.Join(ifMatch, "|") != strings.Join(want, "|") {
		t.Fatalf("If-Match sent: %q", ifMatch)
	}
}
