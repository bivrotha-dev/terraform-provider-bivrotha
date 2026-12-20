package provider

import (
	"strings"
	"testing"
)

func TestExplainTemplateIDRoundTrips(t *testing.T) {
	r := newExplainTemplateResource().(*docResource)
	v := vals{"locale": "es", "code": "rec.popular", "other": "x"}
	id := r.id(v)
	if id != "es/rec.popular" {
		t.Fatalf("id = %q", id)
	}
	got := r.fromID(id)
	if got["locale"] != "es" || got["code"] != "rec.popular" {
		t.Fatalf("fromID = %v", got)
	}
}

func TestExplainTemplateDescribesTheLimits(t *testing.T) {
	r := newExplainTemplateResource().(*docResource)
	if !strings.Contains(r.desc, "300 characters") || !strings.Contains(r.desc, "invalid_template") {
		t.Fatalf("desc = %q", r.desc)
	}
}
