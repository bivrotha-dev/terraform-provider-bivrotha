package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// PF-21: guest_retention_days is set by an update after the create, read back, and cleared when removed.
func TestPropertyGuestRetentionDays(t *testing.T) {
	f, c := newFake(t)
	h := newCRUD(t, c, newPropertyResource().(resource.ResourceWithImportState))
	st := h.create(propertyModel{ID: types.StringUnknown(), OrgID: types.StringUnknown(), NicheNode: s("retail"),
		SharingMode: s("private"), Environment: s("prod"), PublicKey: types.StringUnknown(),
		Domains: types.ListUnknown(types.StringType), CreatedAt: types.StringUnknown(),
		TrustedProxies: types.ListUnknown(types.StringType), TestMode: types.BoolValue(false),
		GuestRetentionDays: types.Int64Value(90)})
	m := get[propertyModel](t, st)
	if m.GuestRetentionDays.ValueInt64() != 90 {
		t.Fatalf("guest_retention_days was not set on create: %+v", m)
	}
	if f.calls[len(f.calls)-1] != "PUT properties/"+m.ID.ValueString() {
		t.Fatalf("create should finish with the update that sets it: %v", f.calls)
	}
	m.GuestRetentionDays = types.Int64Value(180)
	st = h.update(st, m)
	if got := get[propertyModel](t, st); got.GuestRetentionDays.ValueInt64() != 180 {
		t.Fatalf("update: %+v", got)
	}
	m.GuestRetentionDays = types.Int64Null()
	st = h.update(st, m)
	if got := get[propertyModel](t, st); !got.GuestRetentionDays.IsNull() {
		t.Fatalf("removing the attribute should clear it: %+v", got)
	}
	st, _ = h.read(st)
	if got := get[propertyModel](t, st); !got.GuestRetentionDays.IsNull() {
		t.Fatalf("read: %+v", got)
	}
}

// PF-22: shared_device_weight is sent with the rules and read back.
func TestIdentityRulesSharedDeviceWeight(t *testing.T) {
	f, c := newCfgAPI(t)
	r := docCRUD(t, c, newIdentityRulesResource())
	st := docCreate(t, r, map[string]any{"priority": []any{"account_id"}, "limits": "{}", "shared_device_weight": 0.25})
	if f.rules["sharedDeviceWeight"] != 0.25 {
		t.Fatalf("weight not sent: %v", f.rules)
	}
	st, ok := docRead(t, r, st)
	if !ok || attrs(t, st)["shared_device_weight"] != 0.25 {
		t.Fatalf("weight not read back: %v", attrs(t, st))
	}
}

// The schema defaults it to 0.5 (the server default), so a plan always carries it; a value that is
// somehow absent is left out of the body, which keeps the active weight.
func TestIdentityRulesWithoutWeightKeepsTheActiveOne(t *testing.T) {
	f, c := newCfgAPI(t)
	r := docCRUD(t, c, newIdentityRulesResource())
	docCreate(t, r, map[string]any{"priority": []any{"account_id"}, "limits": "{}"})
	if w, sent := f.rules["sharedDeviceWeight"]; sent && w != nil {
		t.Fatalf("an absent weight must not be sent: %v", f.rules)
	}
}
