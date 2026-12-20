package provider

import (
	"reflect"
	"testing"
)

func TestBillingLimitsBodyAlwaysSendsEverything(t *testing.T) {
	// nothing configured: no cap, alert, no budgets, so removing an argument removes the limit
	got := billingLimitsBody(vals{})
	want := vals{"monthlySpendCapUsd": nil, "onCap": nil, "lookupBudgets": []any{}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("empty: %v", got)
	}
	b := []any{map[string]any{"scope": "key", "id": "k1", "monthlyLookupBudget": 5.0}}
	got = billingLimitsBody(vals{"monthlySpendCapUsd": 0.0, "onCap": "block_reads", "lookupBudgets": b})
	if got["monthlySpendCapUsd"] != 0.0 || got["onCap"] != "block_reads" || !reflect.DeepEqual(got["lookupBudgets"], b) {
		t.Fatalf("set: %v", got)
	}
}

func TestBillingLimitsIsOnePerOrg(t *testing.T) {
	r := newBillingLimitsResource().(*docResource)
	if r.id(vals{}) != "billing_limits" || len(r.fromID("billing_limits")) != 0 {
		t.Fatal("the resource is a singleton")
	}
}
