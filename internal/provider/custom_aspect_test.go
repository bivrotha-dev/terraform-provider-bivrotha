package provider

import (
	"context"
	"testing"
)

func TestCustomAspectResourceLifecycle(t *testing.T) {
	row := `{"key":"x.marketplaces_connected","origin":"org","label":"Marketplaces connected","type":"integer","halfLifeDays":30,"relations":[{"type":"correlates_with","to":"marketplace_seller.other_sales_channels","weight":0.6}],"updatedAt":"2026-12-19T00:00:00Z"}`
	c, got := stubAPI(t, map[string]string{
		"PUT /api/v1/aspects/custom/x.marketplaces_connected": row,
		"GET /api/v1/aspects/custom/x.marketplaces_connected": row,
	})
	r := newCustomAspectResource().(*docResource)
	ctx := context.Background()
	v := vals{
		"key": "x.marketplaces_connected", "label": "Marketplaces connected", "type": "integer", "halfLifeDays": float64(30),
		"relations": []any{map[string]any{"type": "correlates_with", "to": "marketplace_seller.other_sales_channels", "weight": 0.6}},
	}
	out, err := r.write(ctx, c, v, nil)
	if err != nil || out["updatedAt"] == nil || r.idOf(v, out) != "x.marketplaces_connected" {
		t.Fatalf("write %v %v", out, err)
	}
	b := (*got)[0].body.(map[string]any)
	if b["type"] != "integer" || b["halfLifeDays"] != float64(30) || b["key"] != nil || len(b["relations"].([]any)) != 1 {
		t.Fatalf("body %v", b)
	}
	if live, err := r.read(ctx, c, r.fromID("x.marketplaces_connected")); err != nil || live["label"] != "Marketplaces connected" {
		t.Fatalf("read %v %v", live, err)
	}
	if gone, err := r.read(ctx, c, vals{"key": "x.nope"}); gone != nil || err != nil {
		t.Fatalf("a missing aspect must read as gone: %v %v", gone, err)
	}
	_ = r.del(ctx, c, v)
	if d := (*got)[len(*got)-1]; d.method != "DELETE" || d.path != "/api/v1/aspects/custom/x.marketplaces_connected" {
		t.Fatalf("delete %v", d)
	}
}
