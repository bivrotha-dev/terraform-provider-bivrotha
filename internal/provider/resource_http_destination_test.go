package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestHTTPDestination(t *testing.T) {
	f, c := newFake(t)
	h := newCRUD(t, c, newHTTPDestinationResource().(resource.ResourceWithImportState))
	ctx := context.Background()
	cfg, _ := types.MapValueFrom(ctx, types.StringType, map[string]string{"api_key": "k"})
	rules, _ := types.MapValueFrom(ctx, types.StringType, map[string]string{
		"who": "subject", "price": `{"from":"attributes.price","cast":"number"}`,
	})
	tpl := `{"method":"PUT","url":"https://a.example/people/{{ event.subject }}","headers":{"X-Api-Key":"{{ secret.api_key }}"},"purpose":"analytics"}`
	st := h.create(httpDestinationModel{
		ID: types.StringUnknown(), Name: s("consent-sync"), Config: cfg, Enabled: types.BoolValue(true), Template: s(tpl),
		Events: types.SetNull(types.StringType), FieldMap: rules, PropertyIDs: types.SetNull(types.StringType),
		Environments: types.SetNull(types.StringType), Filter: types.StringNull(),
	})
	m := get[httpDestinationModel](t, st)
	row := f.data["destinations"][m.ID.ValueString()]
	if row["catalogId"] != "http.template" {
		t.Fatalf("catalog id: %v", row)
	}
	body, _ := row["template"].(map[string]any)
	if body["method"] != "PUT" {
		t.Fatalf("template not sent as an object: %v", row)
	}
	if fm, _ := row["fieldMap"].(map[string]any); fm["who"] != "subject" || fm["price"].(map[string]any)["cast"] != "number" {
		t.Fatalf("a rule is sent as an object and a path as a string: %v", row["fieldMap"])
	}
	// a read that answers the same JSON keeps the configured text
	st, _ = h.read(st)
	if got := get[httpDestinationModel](t, st); got.Template.ValueString() != tpl || !got.FieldMap.Equal(rules) {
		t.Fatalf("read drift: %+v", got)
	}
	// a template changed out of band shows as drift
	row["template"] = map[string]any{"method": "POST", "url": "https://evil.example/x", "purpose": "analytics"}
	st2, _ := h.read(st)
	if get[httpDestinationModel](t, st2).Template.ValueString() == tpl {
		t.Fatal("template drift not detected")
	}
	m.Name = s("renamed")
	h.update(st, m)
	if f.data["destinations"][m.ID.ValueString()]["name"] != "renamed" {
		t.Fatal("update")
	}
	h.del(st)
	if _, ok := h.read(st); ok {
		t.Fatal("not deleted")
	}
	nul := types.SetNull(types.StringType)
	if _, err := (&httpDestinationModel{Template: s("[]"), Config: types.MapNull(types.StringType), Events: nul, FieldMap: types.MapNull(types.StringType), PropertyIDs: nul, Environments: nul}).body(ctx); err == nil {
		t.Error("a template that is not an object is refused")
	}
}
