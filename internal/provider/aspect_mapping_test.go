package provider

import (
	"context"
	"testing"
)

func TestAspectMappingResourceLifecycle(t *testing.T) {
	row := `{"event":"listing_created","sourcePath":"/shipMode","aspect":"marketplace_seller.fulfilment_method","valueMap":{"self":"self_ship"},"unit":null,"updatedAt":"2026-12-19T00:00:00.000Z"}`
	c, got := stubAPI(t, map[string]string{
		"PUT /api/v1/aspects/mappings":    row,
		"GET /api/v1/aspects/mappings":    `{"items":[` + row + `],"total":1,"nextCursor":null}`,
		"DELETE /api/v1/aspects/mappings": ``,
	})
	r := newAspectMappingResource().(*docResource)
	ctx := context.Background()
	v := vals{
		"event": "listing_created", "sourcePath": "/shipMode", "aspect": "marketplace_seller.fulfilment_method",
		"valueMap": map[string]any{"self": "self_ship"},
	}
	out, err := r.write(ctx, c, v, nil)
	if err != nil || out["updatedAt"] == nil {
		t.Fatalf("write %v %v", out, err)
	}
	b := (*got)[0].body.(map[string]any)
	if b["event"] != "listing_created" || b["sourcePath"] != "/shipMode" || b["valueMap"].(map[string]any)["self"] != "self_ship" {
		t.Fatalf("body %v", b)
	}
	id := r.idOf(v, out)
	if id != "listing_created|/shipMode|marketplace_seller.fulfilment_method" {
		t.Fatalf("id %q", id)
	}
	back := r.fromID(id)
	if back["event"] != "listing_created" || back["sourcePath"] != "/shipMode" || back["aspect"] != "marketplace_seller.fulfilment_method" {
		t.Fatalf("fromID %v", back)
	}
	live, err := r.read(ctx, c, back)
	if err != nil || live["valueMap"].(map[string]any)["self"] != "self_ship" {
		t.Fatalf("read %v %v", live, err)
	}
	// another field of the same event is not this mapping: it reads as gone
	if gone, err := r.read(ctx, c, vals{"event": "listing_created", "sourcePath": "/other", "aspect": "marketplace_seller.fulfilment_method"}); gone != nil || err != nil {
		t.Fatalf("a missing mapping must read as gone: %v %v", gone, err)
	}
	if err := r.del(ctx, c, v); err != nil {
		t.Fatal(err)
	}
	d := (*got)[len(*got)-1]
	if d.method != "DELETE" || d.path != "/api/v1/aspects/mappings" {
		t.Fatalf("delete %v", d)
	}
	// a source path with a slash and an aspect with a pipe-free key survive the id round trip
	star := aspectMappingFromID("*|/a/b|x.y")
	if star["event"] != "*" || star["sourcePath"] != "/a/b" || star["aspect"] != "x.y" {
		t.Fatalf("star %v", star)
	}
	if len(aspectMappingFromID("nope")) != 0 {
		t.Fatal("an id without the three parts seeds nothing")
	}
}
