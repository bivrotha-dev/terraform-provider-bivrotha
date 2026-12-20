package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// failing_after, pause_after and degraded_rate are sent on create and replace, and `health` is read
// back from the API's health object (IN-17).
func TestDestinationHealth(t *testing.T) {
	f, c := newFake(t)
	h := newCRUD(t, c, newDestinationResource().(resource.ResourceWithImportState))
	cfg, _ := types.MapValueFrom(context.Background(), types.StringType, map[string]string{"url": "https://a"})
	st := h.create(destinationModel{PropertyIDs: types.SetNull(types.StringType), Environments: types.SetNull(types.StringType), RequirePurposes: types.SetNull(types.StringType), Regions: types.SetNull(types.StringType),
		ID: types.StringUnknown(), CatalogID: s("webhook"), Name: s("hook"), Config: cfg, Enabled: types.BoolValue(true),
		FailingAfter: types.Int64Value(3), PauseAfter: types.Int64Value(0), DegradedRate: types.Float64Value(0.2), Health: types.StringUnknown()})
	m := get[destinationModel](t, st)
	got, _ := f.data["destinations"][m.ID.ValueString()]["health"].(map[string]any)
	if got["failingAfter"] != float64(3) || got["pauseAfter"] != float64(0) || got["degradedRate"] != 0.2 {
		t.Fatalf("thresholds not sent on create: %v", got)
	}
	if m.Health.IsUnknown() {
		t.Fatal("health left unknown after create")
	}
	// the API answers the state next to the thresholds; read surfaces it
	f.data["destinations"][m.ID.ValueString()]["health"] = map[string]any{"state": "paused", "failingAfter": float64(3), "pauseAfter": float64(50), "degradedRate": 0.2}
	st, _ = h.read(st)
	m = get[destinationModel](t, st)
	if m.Health.ValueString() != "paused" || m.PauseAfter.ValueInt64() != 50 {
		t.Fatalf("read: %+v", m)
	}
	m.FailingAfter = types.Int64Value(5)
	m.Health = types.StringUnknown()
	st = h.update(st, m)
	m = get[destinationModel](t, st)
	if got := f.data["destinations"][m.ID.ValueString()]["health"].(map[string]any); got["failingAfter"] != float64(5) {
		t.Fatalf("thresholds not sent on update: %v", got)
	}
	if m.Health.IsUnknown() {
		t.Fatal("health left unknown after update")
	}
}
