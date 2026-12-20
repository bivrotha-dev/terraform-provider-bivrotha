package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

const org = "00000000-0000-0000-0000-00000000000a"

// fakeAPI mimics the /api/v1 routes the provider uses, with their real request/response shapes.
type fakeAPI struct {
	mu    sync.Mutex
	n     int
	data  map[string]map[string]map[string]any // kind -> id -> row
	calls []string
	// lastBody is the JSON body of the latest request.
	lastBody map[string]any
	// state holds the bodies of PUT config/state (DX-71), which are not part of calls.
	state []map[string]any
}

func newFake(t *testing.T) (*fakeAPI, *Client) {
	f := &fakeAPI{data: map[string]map[string]map[string]any{}}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return f, &Client{BaseURL: srv.URL + "/", Token: "tok", Org: org}
}

func (f *fakeAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r.Header.Get("authorization") != "Bearer tok" || r.URL.Query().Get("org") != org || r.URL.Query().Get("orgId") != org {
		http.Error(w, `{"error":"unauthenticated"}`, 401)
		return
	}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/v1/"), "/")
	kind, id := parts[0], ""
	if len(parts) > 1 {
		id = parts[1]
	}
	if kind == "config" && id == "state" {
		var b map[string]any
		_ = json.NewDecoder(r.Body).Decode(&b)
		f.state = append(f.state, b)
		_, _ = w.Write([]byte(`{}`))
		return
	}
	f.calls = append(f.calls, r.Method+" "+strings.Join(parts, "/"))
	var body map[string]any
	_ = json.NewDecoder(r.Body).Decode(&body)
	f.lastBody = body
	if f.data[kind] == nil {
		f.data[kind] = map[string]map[string]any{}
	}
	rows := f.data[kind]
	reply := func(code int, v any) {
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	}
	list := func() []map[string]any {
		out := []map[string]any{}
		for _, v := range rows {
			out = append(out, v)
		}
		return out
	}
	f.n++
	newID := fmt.Sprintf("00000000-0000-0000-0000-%012d", f.n)

	switch {
	case kind == "schemas" && r.Method == http.MethodGet:
		row := rows[r.URL.Query().Get("event")]
		if row == nil {
			reply(404, map[string]any{"error": "not_found"})
			return
		}
		reply(200, row)
	case kind == "schemas" && r.Method == http.MethodDelete:
		name := r.URL.Query().Get("event")
		if rows[name] == nil {
			reply(404, map[string]any{"error": "not_found"})
			return
		}
		delete(rows, name)
		reply(200, map[string]any{"versionsDeleted": 1})
	case kind == "schemas" && r.Method == http.MethodPut:
		name := body["eventName"].(string)
		v := 1.0
		if old := rows[name]; old != nil {
			v = old["version"].(float64) + 1
		}
		body["version"], body["status"] = v, "active"
		rows[name] = body
		reply(200, body)
	case kind == "transformations" && (r.Method == http.MethodPost || r.Method == http.MethodPut):
		name := body["name"].(string)
		v := 1.0
		if old := rows[name]; old != nil {
			v = old["version"].(float64) + 1
		}
		body["id"], body["version"] = name, v
		rows[name] = body
		reply(201, body)
	case r.Method == http.MethodGet && kind == "destinations":
		out := []map[string]any{}
		for _, v := range rows {
			c := map[string]any{}
			for k, x := range v["config"].(map[string]any) {
				c[k] = sha(fmt.Sprint(x))
			}
			cp := map[string]any{}
			for k, x := range v {
				cp[k] = x
			}
			cp["config"] = c
			out = append(out, cp)
		}
		reply(200, map[string]any{"catalog": []any{}, "destinations": out, "items": out})
	case r.Method == http.MethodGet:
		out := list()
		if kind == "sources" {
			for _, s := range out {
				delete(s, "secret")
			}
		}
		reply(200, out)
	case r.Method == http.MethodPost:
		body["id"] = newID
		switch kind {
		case "properties":
			body["publicKey"], body["domains"], body["createdAt"] = "pk_1", []any{}, "2026-01-01T00:00:00Z"
		case "sources":
			body["prefix"] = "sk_" + newID[30:]
			out := map[string]any{"secret": "secret_" + newID}
			for k, v := range body {
				out[k] = v
			}
			rows[newID] = body
			reply(201, out)
			return
		case "destinations":
			body["enabled"] = true
		}
		rows[newID] = body
		reply(201, body)
	case r.Method == http.MethodPut || r.Method == http.MethodPatch:
		row := rows[id]
		if row == nil {
			reply(404, map[string]any{"error": "not_found"})
			return
		}
		for k, v := range body {
			if m, ok := v.(map[string]any); ok && k == "config" && kind == "destinations" && r.Method == http.MethodPatch {
				// PATCH /destinations/{id}: config merges key by key, null removes a key (IN-19)
				cur, _ := row[k].(map[string]any)
				merged := map[string]any{}
				for ck, cv := range cur {
					merged[ck] = cv
				}
				for ck, cv := range m {
					if cv == nil {
						delete(merged, ck)
					} else {
						merged[ck] = cv
					}
				}
				row[k] = merged
				continue
			}
			row[k] = v
		}
		reply(200, row)
	case r.Method == http.MethodDelete:
		if rows[id] == nil {
			reply(404, map[string]any{"error": "not_found"})
			return
		}
		delete(rows, id)
		w.WriteHeader(204)
	default:
		reply(405, nil)
	}
}

// --- harness: drives a resource's CRUD methods directly, the way the framework would ---

type withClient interface {
	Configure(context.Context, resource.ConfigureRequest, *resource.ConfigureResponse)
}

func schemaOf(t *testing.T, r resource.Resource) (tfsdk.State, tfsdk.Plan) {
	var resp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &resp)
	nul := tftypes.NewValue(resp.Schema.Type().TerraformType(context.Background()), nil)
	return tfsdk.State{Schema: resp.Schema, Raw: nul}, tfsdk.Plan{Schema: resp.Schema, Raw: nul}
}

type crud struct {
	t *testing.T
	r resource.ResourceWithImportState
}

func newCRUD(t *testing.T, c *Client, r resource.ResourceWithImportState) crud {
	var resp resource.ConfigureResponse
	r.(withClient).Configure(context.Background(), resource.ConfigureRequest{ProviderData: c}, &resp)
	return crud{t, r}
}

func (h crud) check(what string, d interface{ HasError() bool }, full any) {
	h.t.Helper()
	if d.HasError() {
		h.t.Fatalf("%s: %v", what, full)
	}
}

func (h crud) create(model any) tfsdk.State {
	ctx := context.Background()
	st, pl := schemaOf(h.t, h.r)
	h.check("plan", pl.Set(ctx, model), model)
	resp := resource.CreateResponse{State: st}
	h.r.Create(ctx, resource.CreateRequest{Plan: pl}, &resp)
	h.check("create", resp.Diagnostics, resp.Diagnostics)
	return resp.State
}

func (h crud) read(st tfsdk.State) (tfsdk.State, bool) {
	resp := resource.ReadResponse{State: st}
	h.r.Read(context.Background(), resource.ReadRequest{State: st}, &resp)
	h.check("read", resp.Diagnostics, resp.Diagnostics)
	return resp.State, !resp.State.Raw.IsNull()
}

func (h crud) update(st tfsdk.State, model any) tfsdk.State {
	ctx := context.Background()
	_, pl := schemaOf(h.t, h.r)
	h.check("plan", pl.Set(ctx, model), model)
	resp := resource.UpdateResponse{State: st}
	h.r.Update(ctx, resource.UpdateRequest{Plan: pl, State: st}, &resp)
	h.check("update", resp.Diagnostics, resp.Diagnostics)
	return resp.State
}

func (h crud) del(st tfsdk.State) {
	resp := resource.DeleteResponse{State: st}
	h.r.Delete(context.Background(), resource.DeleteRequest{State: st}, &resp)
	h.check("delete", resp.Diagnostics, resp.Diagnostics)
}

func get[T any](t *testing.T, st tfsdk.State) T {
	var m T
	if d := st.Get(context.Background(), &m); d.HasError() {
		t.Fatal(d)
	}
	return m
}

func s(v string) types.String { return types.StringValue(v) }

// --- tests ---

func TestProperty(t *testing.T) {
	f, c := newFake(t)
	h := newCRUD(t, c, newPropertyResource().(resource.ResourceWithImportState))
	st := h.create(propertyModel{ID: types.StringUnknown(), OrgID: types.StringUnknown(), NicheNode: s("retail"),
		SharingMode: s("network"), Environment: s("prod"), PublicKey: types.StringUnknown(),
		Domains: types.ListUnknown(types.StringType), CreatedAt: types.StringUnknown(),
		TrustedProxies: types.ListUnknown(types.StringType), TestMode: types.BoolValue(true)})
	m := get[propertyModel](t, st)
	if !m.TestMode.ValueBool() {
		t.Fatalf("test_mode was not created on: %+v", m)
	}
	if m.ID.IsNull() || m.OrgID.ValueString() != org || m.SharingMode.ValueString() != "network" || m.PublicKey.ValueString() != "pk_1" {
		t.Fatalf("bad state %+v", m)
	}
	if _, ok := h.read(st); !ok {
		t.Fatal("property vanished")
	}
	m.Environment, m.NicheNode, m.TestMode = s("dev"), types.StringNull(), types.BoolValue(false)
	st = h.update(st, m)
	if got := get[propertyModel](t, st); got.Environment.ValueString() != "dev" || !got.NicheNode.IsNull() || got.ID != m.ID || got.TestMode.ValueBool() {
		t.Fatalf("update: %+v", got)
	}
	h.del(st)
	if _, ok := h.read(st); ok || f.calls[len(f.calls)-2] != "DELETE properties/"+m.ID.ValueString() {
		t.Fatalf("not deleted: %v", f.calls)
	}
}

func TestSource(t *testing.T) {
	f, c := newFake(t)
	h := newCRUD(t, c, newSourceResource().(resource.ResourceWithImportState))
	tags, _ := types.SetValueFrom(context.Background(), types.StringType, []string{"web"})
	events, _ := types.SetValueFrom(context.Background(), types.StringType, []string{"invoice_paid", "refund_*"})
	st := h.create(sourceModel{ID: types.StringUnknown(), Name: s("site"), PropertyID: types.StringNull(), Tags: tags,
		Prefix: types.StringUnknown(), WriteKey: types.StringUnknown(), Origins: types.SetNull(types.StringType), AppIDs: types.SetNull(types.StringType), AllowedIPs: types.SetNull(types.StringType),
		Paused: types.BoolValue(true), AllowedEvents: events, SchemaMode: s("reject"), RatePerSecond: types.Int64Value(25),
		TestMode: types.BoolValue(false), SkewCorrection: types.BoolValue(false)})
	m := get[sourceModel](t, st)
	// EV-71: POST takes no controls, so the provider sends them with a PUT after the create
	if f.calls[0] != "POST sources" || f.calls[1] != "PUT sources/"+m.ID.ValueString() {
		t.Fatalf("calls %v", f.calls)
	}
	if !m.Paused.ValueBool() || len(m.AllowedEvents.Elements()) != 2 || m.SchemaMode.ValueString() != "reject" ||
		m.RatePerSecond.ValueInt64() != 25 || !m.DailyBudget.IsNull() || m.SkewCorrection.ValueBool() {
		t.Fatalf("controls not stored: %+v", m)
	}
	if !strings.HasPrefix(m.WriteKey.ValueString(), "secret_") {
		t.Fatalf("write key not captured: %+v", m)
	}
	st, _ = h.read(st)
	if get[sourceModel](t, st).WriteKey != m.WriteKey {
		t.Fatal("read lost write key")
	}
	m.PropertyID = s("00000000-0000-0000-0000-0000000000ff")
	m.Tags, _ = types.SetValueFrom(context.Background(), types.StringType, []string{"web", "prod"})
	m.Paused, m.SchemaMode, m.RatePerSecond = types.BoolValue(false), types.StringNull(), types.Int64Null()
	m.Name = s("site-renamed")
	st = h.update(st, m)
	if got := get[sourceModel](t, st); got.PropertyID != m.PropertyID || len(got.Tags.Elements()) != 2 || got.WriteKey != m.WriteKey ||
		got.Paused.ValueBool() || !got.SchemaMode.IsNull() || !got.RatePerSecond.IsNull() || got.Name.ValueString() != "site-renamed" ||
		got.ID != m.ID {
		t.Fatalf("update: %+v", got)
	}
	h.del(st)
	if _, ok := h.read(st); ok || f.calls[len(f.calls)-2] != "DELETE sources/"+m.ID.ValueString() {
		t.Fatalf("not deleted: %v", f.calls)
	}
}

func TestDestination(t *testing.T) {
	f, c := newFake(t)
	h := newCRUD(t, c, newDestinationResource().(resource.ResourceWithImportState))
	cfg, _ := types.MapValueFrom(context.Background(), types.StringType, map[string]string{"url": "https://a"})
	st := h.create(withDeliveryDefaults(destinationModel{PropertyIDs: types.SetNull(types.StringType), Environments: types.SetNull(types.StringType), ID: types.StringUnknown(), CatalogID: s("webhook"), Name: s("hook"), Config: cfg, Enabled: types.BoolValue(false)}))
	m := get[destinationModel](t, st)
	if f.calls[len(f.calls)-1] != "PATCH destinations/"+m.ID.ValueString() {
		t.Fatalf("enabled=false not applied: %v", f.calls)
	}
	st, _ = h.read(st)
	if got := get[destinationModel](t, st); !got.Config.Equal(cfg) || got.Enabled.ValueBool() {
		t.Fatalf("read drift: %+v", got)
	}
	// out-of-band config change is surfaced as drift
	f.data["destinations"][m.ID.ValueString()]["config"] = map[string]any{"url": "https://evil"}
	st2, _ := h.read(st)
	if get[destinationModel](t, st2).Config.Equal(cfg) {
		t.Fatal("config drift not detected")
	}
	m.Name = s("hook2")
	m.Enabled = types.BoolValue(true)
	st = h.update(st, m)
	if row := f.data["destinations"][m.ID.ValueString()]; row["name"] != "hook2" || row["enabled"] != true {
		t.Fatalf("update: %v", row)
	}
	h.del(st)
	if _, ok := h.read(st); ok {
		t.Fatal("not deleted")
	}
}

// max_attempts and max_age_hours are sent on create and replace and read back (IN-1).
func TestDestinationRetryLimits(t *testing.T) {
	f, c := newFake(t)
	h := newCRUD(t, c, newDestinationResource().(resource.ResourceWithImportState))
	cfg, _ := types.MapValueFrom(context.Background(), types.StringType, map[string]string{"url": "https://a"})
	st := h.create(withDeliveryDefaults(destinationModel{PropertyIDs: types.SetNull(types.StringType), Environments: types.SetNull(types.StringType), ID: types.StringUnknown(), CatalogID: s("webhook"), Name: s("hook"), Config: cfg,
		Enabled: types.BoolValue(true), MaxAttempts: types.Int64Value(3), MaxAgeHours: types.Int64Value(1)}))
	m := get[destinationModel](t, st)
	row := f.data["destinations"][m.ID.ValueString()]
	if row["maxAttempts"] != float64(3) || row["maxAgeHours"] != float64(1) {
		t.Fatalf("not sent on create: %v", row)
	}
	m.MaxAttempts = types.Int64Value(10)
	st = h.update(st, m)
	if row := f.data["destinations"][m.ID.ValueString()]; row["maxAttempts"] != float64(10) {
		t.Fatalf("not sent on update: %v", row)
	}
	f.data["destinations"][m.ID.ValueString()]["maxAgeHours"] = float64(72) // changed out of band
	st, _ = h.read(st)
	if got := get[destinationModel](t, st); got.MaxAgeHours.ValueInt64() != 72 {
		t.Fatalf("read drift: %+v", got)
	}
}

// on_erasure is sent on create and replace and read back (CS-48); unset it is left to the API default.
func TestDestinationOnErasure(t *testing.T) {
	f, c := newFake(t)
	h := newCRUD(t, c, newDestinationResource().(resource.ResourceWithImportState))
	cfg, _ := types.MapValueFrom(context.Background(), types.StringType, map[string]string{"url": "https://a"})
	st := h.create(withDeliveryDefaults(destinationModel{PropertyIDs: types.SetNull(types.StringType), Environments: types.SetNull(types.StringType), ID: types.StringUnknown(), CatalogID: s("webhook"), Name: s("hook"), Config: cfg,
		Enabled: types.BoolValue(true), OnErasure: s("forward")}))
	m := get[destinationModel](t, st)
	if row := f.data["destinations"][m.ID.ValueString()]; row["onErasure"] != "forward" {
		t.Fatalf("not sent on create: %v", row)
	}
	m.OnErasure = s("none")
	st = h.update(st, m)
	if row := f.data["destinations"][m.ID.ValueString()]; row["onErasure"] != "none" {
		t.Fatalf("not sent on update: %v", row)
	}
	f.data["destinations"][m.ID.ValueString()]["onErasure"] = "forward" // turned on in the dashboard
	st, _ = h.read(st)
	if got := get[destinationModel](t, st); got.OnErasure.ValueString() != "forward" {
		t.Fatalf("read drift: %+v", got)
	}
}

// The destination's request rate (AJ-53, ratePerSec on the wire) is the delivery_max_per_second
// attribute: sent on create and read back; the API leaves an unlimited rate out.
func TestDestinationRatePerSec(t *testing.T) {
	f, c := newFake(t)
	h := newCRUD(t, c, newDestinationResource().(resource.ResourceWithImportState))
	cfg, _ := types.MapValueFrom(context.Background(), types.StringType, map[string]string{"url": "https://a"})
	st := h.create(withDeliveryDefaults(destinationModel{PropertyIDs: types.SetNull(types.StringType), Environments: types.SetNull(types.StringType), ID: types.StringUnknown(), CatalogID: s("webhook"), Name: s("hook"), Config: cfg,
		Enabled: types.BoolValue(true), DeliveryMaxPerSec: types.Float64Value(25)}))
	m := get[destinationModel](t, st)
	row := f.data["destinations"][m.ID.ValueString()]
	if d, _ := row["delivery"].(map[string]any); d["maxPerSecond"] != float64(25) {
		t.Fatalf("not sent on create: %v", row)
	}
	delete(row["delivery"].(map[string]any), "maxPerSecond") // unlimited
	st, _ = h.read(st)
	if got := get[destinationModel](t, st); got.DeliveryMaxPerSec.ValueFloat64() != 0 {
		t.Fatalf("read drift: %+v", got)
	}
}

func TestAudience(t *testing.T) {
	_, c := newFake(t)
	h := newCRUD(t, c, newAudienceResource().(resource.ResourceWithImportState))
	st := h.create(audienceModel{ID: types.StringUnknown(), Name: s("buyers"), Definition: s(`{ "rule": {"event":"purchase"} }`), Purpose: s("analytics"), KMin: types.Int64Value(50),
		PropertyIDs: types.ListNull(types.StringType), Webhook: nullAudienceWebhook()})
	st, _ = h.read(st)
	m := get[audienceModel](t, st)
	if m.Definition.ValueString() != `{ "rule": {"event":"purchase"} }` || m.KMin.ValueInt64() != 50 {
		t.Fatalf("read: %+v", m)
	}
	m.KMin = types.Int64Value(100)
	m.Definition = s(`{"rule":{"event":"refund"}}`)
	st = h.update(st, m)
	if got := get[audienceModel](t, st); got.KMin.ValueInt64() != 100 || got.Definition.ValueString() != `{"rule":{"event":"refund"}}` {
		t.Fatalf("update: %+v", got)
	}
	h.del(st)
	if _, ok := h.read(st); ok {
		t.Fatal("not deleted")
	}
}

func TestSchema(t *testing.T) {
	f, c := newFake(t)
	h := newCRUD(t, c, newSchemaResource().(resource.ResourceWithImportState))
	st := h.create(schemaModel{ID: types.StringUnknown(), EventName: s("order.placed"), JSONSchema: s(`{"type":"object"}`),
		DefaultSharing: s("private"), Version: types.Int64Unknown(), Status: types.StringUnknown()})
	st, _ = h.read(st)
	m := get[schemaModel](t, st)
	if m.ID.ValueString() != "order.placed" || m.Version.ValueInt64() != 1 {
		t.Fatalf("read: %+v", m)
	}
	m.JSONSchema = s(`{"type":"object","required":["id"]}`)
	m.Version = types.Int64Unknown()
	st = h.update(st, m)
	if get[schemaModel](t, st).Version.ValueInt64() != 2 {
		t.Fatal("update did not publish a version")
	}
	h.del(st)
	if _, ok := h.read(st); ok || f.calls[len(f.calls)-2] != "DELETE schemas" {
		t.Fatalf("not deleted: %v", f.calls)
	}
}

// nullAudienceWebhook is an unset `webhook` block, typed as the schema types it.
func nullAudienceWebhook() types.Object {
	return types.ObjectNull(map[string]attr.Type{
		"features": types.StringType, "traits": types.ListType{ElemType: types.StringType}, "event": types.BoolType,
	})
}

func strSet(xs ...string) types.Set {
	vs := make([]attr.Value, len(xs))
	for i, x := range xs {
		vs[i] = types.StringValue(x)
	}
	return types.SetValueMust(types.StringType, vs)
}

func TestTransformation(t *testing.T) {
	_, c := newFake(t)
	h := newCRUD(t, c, newTransformationResource().(resource.ResourceWithImportState))
	st := h.create(transformationModel{ID: types.StringUnknown(), Name: s("strip"), EventName: s("*"), Kind: s("dsl"),
		Spec: s(`{"ops":[]}`), Source: s(""), PropertyIDs: strSet(), Sources: strSet("shop-web"), Connectors: strSet(),
		Order: types.Int64Value(10), Version: types.Int64Unknown()})
	st, _ = h.read(st)
	m := get[transformationModel](t, st)
	if m.ID.ValueString() != "strip" || m.Version.ValueInt64() != 1 {
		t.Fatalf("read: %+v", m)
	}
	// scope and order round-trip through the API
	if m.Order.ValueInt64() != 10 || len(m.Sources.Elements()) != 1 || len(m.PropertyIDs.Elements()) != 0 {
		t.Fatalf("scope and order not read back: %+v", m)
	}
	m.Kind, m.Source, m.Version = s("js"), s("export default e => e"), types.Int64Unknown()
	m.Sources, m.Connectors = strSet(), strSet("billing")
	st = h.update(st, m)
	if got := get[transformationModel](t, st); got.Version.ValueInt64() != 2 || got.Kind.ValueString() != "js" ||
		len(got.Sources.Elements()) != 0 || len(got.Connectors.Elements()) != 1 || got.Order.ValueInt64() != 10 {
		t.Fatalf("update: %+v", got)
	}
	h.del(st)
	if _, ok := h.read(st); ok {
		t.Fatal("not deactivated")
	}
}

func TestClientErrors(t *testing.T) {
	_, c := newFake(t)
	c.Token = "wrong"
	if _, err := c.list(context.Background(), "audiences"); err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatalf("want 401, got %v", err)
	}
}

// The coverage tables in the docs (tools/docs-facts/terraform-coverage.mjs) list the pages under
// docs/, so every registered type needs its page and every page a registered type.
func TestEveryRegisteredTypeHasADocsPage(t *testing.T) {
	ctx := context.Background()
	p := &bivrothaProvider{}
	check := func(dir string, names []string) {
		t.Helper()
		want := map[string]bool{}
		for _, n := range names {
			page := strings.TrimPrefix(n, "bivrotha_") + ".md"
			want[page] = true
			if _, err := os.Stat(filepath.Join("..", "..", "docs", dir, page)); err != nil {
				t.Errorf("%s has no page docs/%s/%s", n, dir, page)
			}
		}
		pages, err := os.ReadDir(filepath.Join("..", "..", "docs", dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range pages {
			if !want[e.Name()] {
				t.Errorf("docs/%s/%s documents a type the provider does not register", dir, e.Name())
			}
		}
	}
	var res, ds []string
	for _, f := range p.Resources(ctx) {
		var m resource.MetadataResponse
		f().Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "bivrotha"}, &m)
		res = append(res, m.TypeName)
	}
	for _, f := range p.DataSources(ctx) {
		var m datasource.MetadataResponse
		f().Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "bivrotha"}, &m)
		ds = append(ds, m.TypeName)
	}
	check("resources", res)
	check("data-sources", ds)
}

func TestAudienceDefinitionShortForm(t *testing.T) {
	short := s(`{"version":2,"root":{"op":"and","children":[{"op":"leaf","predicate":{"type":"event","name":"a","where":[{"path":"x","op":"neq","value":1}],"count":1,"window_days":3}},{"op":"leaf","predicate":{"type":"sequence","first":"a","then":"b","within_days":1,"window_days":2}}]}}`)
	live := map[string]any{"version": 2, "root": map[string]any{"op": "and", "children": []any{
		map[string]any{"op": "leaf", "predicate": map[string]any{"type": "event", "name": "a", "where": []any{map[string]any{"path": "x", "op": "ne", "value": 1}}, "op": "gte", "count": 1, "window_days": 3}},
		map[string]any{"op": "leaf", "predicate": map[string]any{"type": "sequence", "first": "a", "then": "b", "then_absent": false, "within_days": 1, "window_days": 2}},
	}}}
	if got := audienceDefinition(short, live); got != short {
		t.Fatalf("short form drifted: %s", got.ValueString())
	}
	live["version"] = 3
	if got := audienceDefinition(short, live); got == short {
		t.Fatal("a real difference was hidden")
	}
}
