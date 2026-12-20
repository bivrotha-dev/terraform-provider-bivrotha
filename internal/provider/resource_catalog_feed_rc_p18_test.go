package provider

import (
	"context"
	"testing"
)

// RC-43, RC-46: the request headers are sensitive and write-only, and every new setting is sent in
// place (a PATCH that keeps the id and the hook token).
func TestCatalogFeedHeadersAndGuard(t *testing.T) {
	r := newCatalogFeedResource().(*docResource)
	want := map[string]bool{"headers": false, "layout": false, "alert_after_failures": false, "max_delete_share": false}
	for _, f := range r.fields {
		if _, ok := want[f.tf]; !ok {
			continue
		}
		want[f.tf] = true
		if f.replace {
			t.Errorf("%s must update in place", f.tf)
		}
		if f.tf == "headers" && (!f.sensitive || !f.writeOnly) {
			t.Errorf("headers must be sensitive and write-only")
		}
	}
	for k, seen := range want {
		if !seen {
			t.Errorf("missing field %s", k)
		}
	}
	c, got := stubAPI(t, map[string]string{
		"PATCH /api/v1/catalogs/feeds": `{"id":"f1","catalog":"shop","layout":"index","headerNames":["Authorization"]}`,
	})
	next := vals{
		"$id": "f1", "catalog": "shop", "url": "https://h.test/i.json", "format": "json",
		"layout": "index", "alertAfterFailures": 1.0, "maxDeleteShare": 0.4,
		"headers": map[string]any{"Authorization": "Bearer t"},
	}
	prior := vals{"$id": "f1", "hookToken": "bvfeed_abc"}
	row, err := r.write(context.Background(), c, next, prior)
	if err != nil || row["hookToken"] != "bvfeed_abc" {
		t.Fatalf("update %v %v", row, err)
	}
	last := (*got)[len(*got)-1]
	body, _ := last.body.(map[string]any)
	if last.method != "PATCH" || body["layout"] != "index" || body["alertAfterFailures"] != 1.0 || body["maxDeleteShare"] != 0.4 {
		t.Fatalf("patch %v", last)
	}
	if h, ok := body["headers"].(map[string]any); !ok || h["Authorization"] != "Bearer t" {
		t.Fatalf("headers must be sent: %v", body)
	}
}
