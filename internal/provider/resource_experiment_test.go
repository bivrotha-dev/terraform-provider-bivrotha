package provider

import (
	"encoding/json"
	"reflect"
	"testing"
)

func parse(t *testing.T, s string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestCanonMetricDropsDefaults(t *testing.T) {
	if got := canonMetric(parse(t, `{"key":"buy","event":"buy","where":[],"kind":"conversion"}`)); got != "buy" {
		t.Fatalf("got %v", got)
	}
	got := canonMetric(parse(t, `{"key":"listing_created","event":"listing_created","kind":"count","where":[],"window_secs":604800}`))
	want := parse(t, `{"event":"listing_created","kind":"count","windowSecs":604800}`)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
	if metricKeyOf("Add.To Cart") != "add.to_cart" || metricKeyOf("1st") != "m_1st" {
		t.Fatal("key slug")
	}
}

func TestReconcileKeepsTheConfiguredForm(t *testing.T) {
	want := vals{
		"primaryMetricSpec": parse(t, `{"event":"listing_created","kind":"count"}`),
		"guardrails":        parse(t, `[{"event":"refund","max_drop_pct":5},{"metric":{"event":"err","kind":"count"},"direction":"rise","maxChangePct":10,"minExposed":100}]`),
	}
	row := vals{
		"primaryMetricSpec": parse(t, `{"key":"listing_created","event":"listing_created","kind":"count","where":[]}`),
		"guardrails":        parse(t, `[{"event":"refund","max_drop_pct":5,"maxDropPct":5},{"event":"err","direction":"rise","maxChangePct":10,"minExposed":100,"metric":{"key":"err","event":"err","kind":"count","where":[]}}]`),
	}
	reconcileMetrics(row, want)
	if !reflect.DeepEqual(row["primaryMetricSpec"], want["primaryMetricSpec"]) || !reflect.DeepEqual(row["guardrails"], want["guardrails"]) {
		t.Fatalf("not reconciled: %v", row)
	}
	// A real difference stays visible.
	row2 := vals{"primaryMetricSpec": parse(t, `{"event":"listing_created","kind":"sum"}`)}
	reconcileMetrics(row2, vals{"primaryMetricSpec": want["primaryMetricSpec"]})
	if reflect.DeepEqual(row2["primaryMetricSpec"], want["primaryMetricSpec"]) {
		t.Fatal("a different kind must not be hidden")
	}
}
