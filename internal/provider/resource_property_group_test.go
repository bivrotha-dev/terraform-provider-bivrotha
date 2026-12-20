package provider

import (
	"context"
	"testing"
)

const groupJSON = `{"id":"g1","name":"acme","selector":"brand=acme","isolateProfiles":true,"identitySpace":"g1","propertyCount":2}`

func TestPropertyGroupCreateUpdateDelete(t *testing.T) {
	c, got := stubAPI(t, map[string]string{
		"POST /api/v1/property-groups":      groupJSON,
		"PATCH /api/v1/property-groups/g1":  groupJSON,
		"GET /api/v1/property-groups":       "[" + groupJSON + "]",
		"DELETE /api/v1/property-groups/g1": `{"id":"g1","deleted":true}`,
	})
	r := newPropertyGroupResource().(*docResource)
	ctx := context.Background()
	row, err := r.write(ctx, c, vals{"name": "acme", "selector": "brand=acme", "isolateProfiles": true}, nil)
	if err != nil || row["id"] != "g1" || row["identitySpace"] != "g1" {
		t.Fatalf("create: %v %v", row, err)
	}
	if len(*got) != 1 || (*got)[0].method != "POST" {
		t.Fatalf("calls %v", *got)
	}
	if _, err := r.write(ctx, c, vals{"name": "acme", "selector": "brand=acme,tier=x", "isolateProfiles": true}, vals{"$id": "g1"}); err != nil {
		t.Fatal(err)
	}
	last := (*got)[len(*got)-1]
	if last.method != "PATCH" || last.path != "/api/v1/property-groups/g1" {
		t.Fatalf("update call %+v", last)
	}
	if b, _ := last.body.(map[string]any); b["selector"] != "brand=acme,tier=x" {
		t.Fatalf("update body %v", last.body)
	}
	live, err := r.read(ctx, c, vals{"$id": "g1"})
	if err != nil || live["name"] != "acme" {
		t.Fatalf("read: %v %v", live, err)
	}
	if err := r.del(ctx, c, vals{"$id": "g1"}); err != nil {
		t.Fatal(err)
	}
}
