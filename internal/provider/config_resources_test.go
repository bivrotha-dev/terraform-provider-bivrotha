package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// cfgAPI fakes the config-as-code routes with their real shapes (flags per property, journeys, members, identity rules).
type cfgAPI struct {
	mu       sync.Mutex
	flags    map[string]map[string]any // key -> flag
	journeys []map[string]any
	members  []map[string]any
	rules    map[string]any
	headers  []string
	calls    []string
}

func newCfgAPI(t *testing.T) (*cfgAPI, *Client) {
	f := &cfgAPI{flags: map[string]map[string]any{}}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return f, &Client{BaseURL: srv.URL, Token: "tok", Org: org, ConfirmEnv: "prod"}
}

func (f *cfgAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p := strings.TrimPrefix(r.URL.Path, "/api/v1/")
	f.calls = append(f.calls, r.Method+" "+p)
	f.headers = append(f.headers, r.Header.Get("x-confirm-environment"))
	var b map[string]any
	_ = json.NewDecoder(r.Body).Decode(&b)
	reply := func(v any) { _ = json.NewEncoder(w).Encode(v) }
	switch {
	case p == "flags" && r.Method == http.MethodGet:
		out := []any{}
		for _, x := range f.flags {
			out = append(out, x)
		}
		reply(out)
	case strings.HasPrefix(p, "flags/") && r.Method == http.MethodPut:
		f.flags[strings.TrimPrefix(p, "flags/")] = b
		reply(b)
	case strings.HasPrefix(p, "flags/") && r.Method == http.MethodDelete:
		delete(f.flags, strings.TrimPrefix(p, "flags/"))
		reply(map[string]any{"key": strings.TrimPrefix(p, "flags/")})
	case p == "journeys" && r.Method == http.MethodGet:
		reply(f.journeys)
	case p == "journeys" && r.Method == http.MethodPost:
		f.journeys = append(f.journeys, map[string]any{"id": "j1", "name": b["name"], "status": "draft", "definition": nil})
		reply(map[string]any{"id": "j1"})
	case strings.HasPrefix(p, "journeys/"):
		for _, j := range f.journeys {
			if b["definition"] != nil {
				j["definition"] = b["definition"]
			}
			if b["status"] != nil {
				j["status"] = b["status"]
			}
		}
		reply(map[string]any{})
	case p == "users" && r.Method == http.MethodGet:
		reply(f.members)
	case p == "users" && r.Method == http.MethodPost:
		f.members = []map[string]any{{"userId": "u1", "email": b["email"], "role": b["role"], "propertyId": nil}}
		reply(map[string]any{"ok": true})
	case p == "identity/rules" && r.Method == http.MethodGet:
		reply(map[string]any{"rules": f.rules, "merges": []any{}})
	case p == "identity/rules" && r.Method == http.MethodPost:
		f.rules = map[string]any{"version": 1, "priority": b["priority"], "limits": b["limits"], "sharedDeviceWeight": b["sharedDeviceWeight"]}
		reply(f.rules)
	default:
		w.WriteHeader(404)
	}
}

// rawPlan builds a plan object from Go values (attributes not given are null, id unknown).
func rawPlan(t *testing.T, r resource.Resource, v map[string]any) tfsdk.Plan {
	_, pl := schemaOf(t, r)
	typ := pl.Raw.Type()
	at := typ.(tftypes.Object).AttributeTypes
	m := map[string]tftypes.Value{}
	for k, ty := range at {
		if k == "id" {
			m[k] = tftypes.NewValue(ty, tftypes.UnknownValue)
			continue
		}
		m[k] = fromGo(ty, v[k])
	}
	pl.Raw = tftypes.NewValue(typ, m)
	return pl
}

func attrs(t *testing.T, st tfsdk.State) map[string]any {
	m := map[string]tftypes.Value{}
	if err := st.Raw.As(&m); err != nil {
		t.Fatal(err)
	}
	out := map[string]any{}
	for k, v := range m {
		out[k] = toGo(v)
	}
	return out
}

func docCRUD(t *testing.T, c *Client, r resource.Resource) *docResource {
	d := r.(*docResource)
	var resp resource.ConfigureResponse
	d.Configure(context.Background(), resource.ConfigureRequest{ProviderData: c}, &resp)
	return d
}

func docCreate(t *testing.T, d *docResource, v map[string]any) tfsdk.State {
	st, _ := schemaOf(t, d)
	resp := resource.CreateResponse{State: st}
	d.Create(context.Background(), resource.CreateRequest{Plan: rawPlan(t, d, v)}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	return resp.State
}

func docRead(t *testing.T, d *docResource, st tfsdk.State) (tfsdk.State, bool) {
	resp := resource.ReadResponse{State: st}
	d.Read(context.Background(), resource.ReadRequest{State: st}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatal(resp.Diagnostics)
	}
	return resp.State, !resp.State.Raw.IsNull()
}

func TestFlagResource(t *testing.T) {
	f, c := newCfgAPI(t)
	d := docCRUD(t, c, newFlagResource())
	st := docCreate(t, d, map[string]any{"property_id": "p1", "key": "checkout", "enabled": true,
		"default_variant": "off", "variants": `[{"key":"on","weight":1}]`, "rollout_pct": 100.0})
	a := attrs(t, st)
	if a["id"] != "p1/checkout" || f.flags["checkout"]["rolloutPct"] != 100.0 || f.headers[0] != "prod" {
		t.Fatalf("create: %v %v %v", a, f.flags, f.headers)
	}
	if f.flags["checkout"]["purpose"] != "personalization" || f.flags["checkout"]["bucketBy"] != "subject" {
		t.Fatalf("purpose and bucket_by default on write: %v", f.flags["checkout"])
	}
	if p, ok := f.flags["checkout"]["prerequisites"].([]any); !ok || len(p) != 0 {
		t.Fatalf("prerequisites default to none on write: %v", f.flags["checkout"])
	}
	// AJ-74: prerequisites and an exclusion share go to the API as given.
	docCreate(t, d, map[string]any{"property_id": "p1", "key": "layered", "enabled": true,
		"default_variant": "off", "variants": `[{"key":"on","weight":1}]`, "rollout_pct": 100.0,
		"prerequisites": `[{"flag":"checkout","variant":"on"}]`, "exclusion_group": "pricing", "exclusion_share": 25.0})
	if l := f.flags["layered"]; l["exclusionGroup"] != "pricing" || l["exclusionShare"] != 25.0 ||
		len(l["prerequisites"].([]any)) != 1 {
		t.Fatalf("prerequisites and exclusion: %v", l)
	}
	delete(f.flags, "layered")
	// Drift: someone disables it in the dashboard; read reflects it, variants JSON keeps its text.
	f.flags["checkout"]["enabled"] = false
	st, ok := docRead(t, d, st)
	a = attrs(t, st)
	if !ok || a["enabled"] != false || a["variants"] != `[{"key":"on","weight":1}]` {
		t.Fatalf("read: %v", a)
	}
	// Import by id seeds the keys.
	imp, _ := schemaOf(t, d)
	// Build a fresh map: As hands back the state's own map, so nulling it in place would wipe st.
	cur := map[string]tftypes.Value{}
	_ = st.Raw.As(&cur)
	m := map[string]tftypes.Value{}
	for k, v := range cur {
		m[k] = tftypes.NewValue(v.Type(), nil)
	}
	m["id"] = tftypes.NewValue(tftypes.String, "p1/checkout")
	imp.Raw = tftypes.NewValue(st.Raw.Type(), m)
	if st2, ok := docRead(t, d, imp); !ok || attrs(t, st2)["default_variant"] != "off" {
		t.Fatalf("import read: %v", attrs(t, st2))
	}
	resp := resource.DeleteResponse{State: st}
	d.Delete(context.Background(), resource.DeleteRequest{State: st}, &resp)
	if _, ok := docRead(t, d, st); ok || len(f.flags) != 0 {
		t.Fatalf("not deleted: %v %v %v", f.calls, f.flags, resp.Diagnostics)
	}
}

func TestJourneyResource(t *testing.T) {
	f, c := newCfgAPI(t)
	d := docCRUD(t, c, newJourneyResource())
	st := docCreate(t, d, map[string]any{"name": "welcome", "status": "live", "definition": `{"steps":[]}`})
	if attrs(t, st)["id"] != "j1" || f.journeys[0]["status"] != "live" {
		t.Fatalf("create: %v %v", attrs(t, st), f.journeys)
	}
	resp := resource.DeleteResponse{State: st}
	d.Delete(context.Background(), resource.DeleteRequest{State: st}, &resp)
	if f.journeys[0]["status"] != "paused" || len(resp.Diagnostics.Warnings()) != 1 {
		t.Fatalf("destroy should pause with a warning: %v", f.journeys)
	}
}

func TestMemberAndIdentityRules(t *testing.T) {
	f, c := newCfgAPI(t)
	m := docCRUD(t, c, newMemberResource())
	st := docCreate(t, m, map[string]any{"email": "a@x.test", "role": "approver"})
	if attrs(t, st)["id"] != "a@x.test/*" {
		t.Fatalf("member id: %v", attrs(t, st))
	}
	if _, ok := docRead(t, m, st); !ok {
		t.Fatal("member vanished")
	}
	r := docCRUD(t, c, newIdentityRulesResource())
	st = docCreate(t, r, map[string]any{"priority": []any{"account_id", "contact_token"}, "limits": "{}"})
	st, ok := docRead(t, r, st)
	if !ok || len(attrs(t, st)["priority"].([]any)) != 2 || f.rules == nil {
		t.Fatalf("rules: %v", attrs(t, st))
	}
	// the shared-device cap travels in the same limits object (EV-85)
	docCreate(t, r, map[string]any{"priority": []any{"account_id"}, "limits": `{"account_id_per_property_id":2}`})
	if l, _ := f.rules["limits"].(map[string]any); l["account_id_per_property_id"] != float64(2) {
		t.Fatalf("the cap was not sent: %v", f.rules["limits"])
	}
}
