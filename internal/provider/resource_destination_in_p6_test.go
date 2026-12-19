package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// withDeliveryDefaults fills the IN-20, IN-22 and IN-26 attributes a model built by hand leaves unset,
// the way the schema's defaults would for a plan.
func withDeliveryDefaults(m destinationModel) destinationModel {
	if m.RequirePurposes.IsNull() {
		m.RequirePurposes = types.SetNull(types.StringType)
	}
	if m.Regions.IsNull() {
		m.Regions = types.SetNull(types.StringType)
	}
	if m.AcceptTestEvents.IsNull() {
		m.AcceptTestEvents = types.BoolValue(false)
	}
	if m.DeliveryMaxBatch.IsNull() {
		m.DeliveryMaxBatch = types.Int64Value(1)
	}
	if m.DeliveryMaxPerSec.IsNull() {
		m.DeliveryMaxPerSec = types.Float64Null()
	}
	if m.DeliveryOrdering.IsNull() {
		m.DeliveryOrdering = types.StringValue("none")
	}
	return m
}

// An update is a PATCH that sends only the config keys that changed (IN-19), and the consent, test and
// delivery attributes go and come back (IN-20, IN-22, IN-26).
func TestDestinationPatchesAndTakesConsentAndDelivery(t *testing.T) {
	f, c := newFake(t)
	h := newCRUD(t, c, newDestinationResource().(resource.ResourceWithImportState))
	ctx := context.Background()
	cfg, _ := types.MapValueFrom(ctx, types.StringType, map[string]string{"pixel_id": "123456", "access_token": "tok-1"})
	purposes, _ := types.SetValueFrom(ctx, types.StringType, []string{"personalization"})
	regions, _ := types.SetValueFrom(ctx, types.StringType, []string{"EU", "US-CA"})
	st := h.create(withDeliveryDefaults(destinationModel{
		PropertyIDs: types.SetNull(types.StringType), Environments: types.SetNull(types.StringType),
		ID: types.StringUnknown(), CatalogID: s("webhook"), Name: s("hook"), Config: cfg, Enabled: types.BoolValue(true),
		AcceptTestEvents: types.BoolValue(true), RequirePurposes: purposes, Regions: regions,
		DeliveryMaxBatch: types.Int64Value(50), DeliveryMaxPerSec: types.Float64Value(2), DeliveryOrdering: s("per_subject"),
	}))
	m := get[destinationModel](t, st)
	row := f.data["destinations"][m.ID.ValueString()]
	d, _ := row["delivery"].(map[string]any)
	if row["acceptTestEvents"] != true || d["maxBatch"] != float64(50) || d["maxPerSecond"] != float64(2) || d["ordering"] != "per_subject" {
		t.Fatalf("not sent on create: %v", row)
	}
	if got, _ := row["regions"].([]any); len(got) != 2 {
		t.Fatalf("regions: %v", row)
	}
	// rotate one key: the update names that key alone
	next, _ := types.MapValueFrom(ctx, types.StringType, map[string]string{"pixel_id": "123456", "access_token": "tok-2"})
	m.Config = next
	m.DeliveryMaxPerSec = types.Float64Null()
	st = h.update(st, m)
	if f.calls[len(f.calls)-1] != "PATCH destinations/"+m.ID.ValueString() {
		t.Fatalf("an update is a PATCH: %v", f.calls)
	}
	if cfg, _ := f.lastBody["config"].(map[string]any); len(cfg) != 1 || cfg["access_token"] != "tok-2" {
		t.Fatalf("only the changed key goes: %v", f.lastBody)
	}
	// a key dropped from the file is removed with null
	only, _ := types.MapValueFrom(ctx, types.StringType, map[string]string{"access_token": "tok-2"})
	m.Config = only
	h.update(st, m)
	if cfg, _ := f.lastBody["config"].(map[string]any); len(cfg) != 1 {
		t.Fatalf("a dropped key is sent as null: %v", f.lastBody)
	} else if v, ok := cfg["pixel_id"]; !ok || v != nil {
		t.Fatalf("a dropped key is sent as null: %v", f.lastBody)
	}
}
