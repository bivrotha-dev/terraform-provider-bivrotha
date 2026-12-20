package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// AJ-16, AJ-17: the dwell time, the exit grace and emit reach the API; emit is sent but never read back.
func TestAudienceWaitsAndEmit(t *testing.T) {
	f, c := newFake(t)
	h := newCRUD(t, c, newAudienceResource().(resource.ResourceWithImportState))
	st := h.create(audienceModel{ID: types.StringUnknown(), Name: s("carts"), Definition: s(`{"rule":{"event":"cart"}}`), Purpose: s("analytics"),
		KMin: types.Int64Value(50), EnterAfterSecs: types.Int64Value(120), ExitGraceSecs: types.Int64Value(30), Emit: s("none"),
		PropertyIDs: types.ListNull(types.StringType), Webhook: nullAudienceWebhook()})
	m := get[audienceModel](t, st)
	row := f.data["audiences"][m.ID.ValueString()]
	if row["enterAfterSecs"] != float64(120) || row["exitGraceSecs"] != float64(30) || row["emit"] != "none" {
		t.Fatalf("not sent on create: %v", row)
	}
	m.ExitGraceSecs = types.Int64Value(60)
	st = h.update(st, m)
	if row := f.data["audiences"][m.ID.ValueString()]; row["exitGraceSecs"] != float64(60) {
		t.Fatalf("not sent on update: %v", row)
	}
	f.data["audiences"][m.ID.ValueString()]["enterAfterSecs"] = float64(300) // changed out of band
	st, _ = h.read(st)
	got := get[audienceModel](t, st)
	if got.EnterAfterSecs.ValueInt64() != 300 || got.Emit.ValueString() != "none" {
		t.Fatalf("read drift or lost emit: %+v", got)
	}
}
