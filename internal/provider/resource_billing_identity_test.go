package provider

import (
	"reflect"
	"testing"
)

func TestBillingIdentityBodyAlwaysSendsCaps(t *testing.T) {
	got := billingIdentityBody(vals{"billingOrgId": "p1"})
	want := vals{"billingOrgId": "p1", "quotaCaps": map[string]any{}, "autoConnect": false}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("no caps: %v", got)
	}
	caps := map[string]any{"accepted_events": 1000.0}
	got = billingIdentityBody(vals{"billingOrgId": "p1", "quotaCaps": caps, "platform": "x"})
	if !reflect.DeepEqual(got["quotaCaps"], caps) || got["platform"] != "x" {
		t.Fatalf("caps: %v", got)
	}
}

func TestBillingIdentityIsOnePerOrg(t *testing.T) {
	r := newBillingIdentityResource().(*docResource)
	if r.id(vals{}) != "billing_identity" || len(r.fromID("billing_identity")) != 0 {
		t.Fatal("the resource is a singleton")
	}
}

func TestMemberTakesIncludeChildOrgs(t *testing.T) {
	for _, fld := range newMemberResource().(*docResource).fields {
		if fld.tf == "include_child_orgs" {
			return
		}
	}
	t.Fatal("member lacks include_child_orgs")
}
