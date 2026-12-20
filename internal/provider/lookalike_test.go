package provider

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestLookalikeConfigBodyEnforcesTheFloor(t *testing.T) {
	base := vals{"k": 100.0, "horizonDays": 30.0, "networkOptIn": true, "dpEpsilon": 1.0,
		"outcomes": []any{"conversion"}, "blockWeights": map[string]any{"A": 0.35}}
	got, err := lookalikeConfigBody(base)
	if err != nil {
		t.Fatal(err)
	}
	want := vals{"k": 100, "horizonDays": 30, "networkOptIn": true, "dpEpsilon": 1.0,
		"outcomes": []any{"conversion"}, "blockWeights": map[string]any{"A": 0.35}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
	off, _ := lookalikeConfigBody(vals{"k": 50.0, "horizonDays": 7.0})
	if off["dpEpsilon"] != nil || off["networkOptIn"] != false {
		t.Fatalf("defaults: %v", off)
	}
	for _, bad := range []vals{
		{"k": 49.0, "horizonDays": 30.0},
		{"k": 1001.0, "horizonDays": 30.0},
		{"k": 60.5, "horizonDays": 30.0},
		{"horizonDays": 30.0},
		{"k": 50.0, "horizonDays": 6.0},
		{"k": 50.0, "horizonDays": 181.0},
		{"k": 50.0, "horizonDays": 30.0, "dpEpsilon": 0.0},
	} {
		if _, err := lookalikeConfigBody(bad); err == nil {
			t.Errorf("%v: want error", bad)
		}
	}
}

// EV-51: the revenue stream a customer's value is read from is sent when set and left out when not.
func TestLookalikeConfigBodyCarriesTheValueStream(t *testing.T) {
	got, err := lookalikeConfigBody(vals{"k": 100.0, "horizonDays": 30.0, "ltvStream": "gmv"})
	if err != nil || got["ltvStream"] != "gmv" {
		t.Fatalf("%v %v", got, err)
	}
	got, err = lookalikeConfigBody(vals{"k": 100.0, "horizonDays": 30.0})
	if _, has := got["ltvStream"]; err != nil || has {
		t.Fatalf("%v %v", got, err)
	}
}

// RC-97: the vector schema is sent when set, left out when not, and only lk.v1 or lk.v2 is accepted.
func TestLookalikeConfigBodyCarriesTheSchema(t *testing.T) {
	got, err := lookalikeConfigBody(vals{"k": 100.0, "horizonDays": 30.0, "schema": "lk.v2"})
	if err != nil || got["schema"] != "lk.v2" {
		t.Fatalf("%v %v", got, err)
	}
	got, err = lookalikeConfigBody(vals{"k": 100.0, "horizonDays": 30.0})
	if _, has := got["schema"]; err != nil || has {
		t.Fatalf("%v %v", got, err)
	}
	if _, err := lookalikeConfigBody(vals{"k": 100.0, "horizonDays": 30.0, "schema": "lk.v3"}); err == nil {
		t.Fatal("lk.v3: want error")
	}
}

type rec struct {
	method, path string
	body         any
}

func stubAPI(t *testing.T, reply map[string]string) (*Client, *[]rec) {
	var got []rec
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		var body any
		_ = json.Unmarshal(b, &body)
		got = append(got, rec{r.Method, r.URL.Path, body})
		if s, ok := reply[r.Method+" "+r.URL.Path]; ok {
			_, _ = io.WriteString(w, s)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	t.Cleanup(srv.Close)
	return &Client{BaseURL: srv.URL, Org: "o"}, &got
}

func TestLookalikeConfigResourceRoundTrip(t *testing.T) {
	c, got := stubAPI(t, map[string]string{
		"PUT /api/v1/lookalike/config": `{}`,
		"GET /api/v1/lookalike/config": `{"k":80,"horizonDays":30,"networkOptIn":false,"dpEpsilon":null}`,
	})
	r := newLookalikeConfigResource().(*docResource)
	ctx := context.Background()
	if _, err := r.write(ctx, c, vals{"k": 80.0, "horizonDays": 30.0}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := r.write(ctx, c, vals{"k": 10.0, "horizonDays": 30.0}, nil); err == nil || !strings.Contains(err.Error(), "privacy floor") {
		t.Fatalf("k below floor: %v", err)
	}
	row, err := r.read(ctx, c, nil)
	if err != nil || row["k"] != 80.0 {
		t.Fatalf("read %v %v", row, err)
	}
	if err := r.del(ctx, c, nil); err != nil {
		t.Fatal(err)
	}
	if len(*got) != 3 || (*got)[0].body.(map[string]any)["k"] != 80.0 {
		t.Fatalf("calls %v", *got)
	}
	if d := (*got)[2]; d.method != "PUT" || d.body.(map[string]any)["k"] != 50.0 || d.body.(map[string]any)["blockWeightsPreset"] != "balanced" {
		t.Fatalf("destroy restores defaults: %v", d)
	}
}

func TestLookalikeConfigBlockWeightsPreset(t *testing.T) {
	base := vals{"k": 50.0, "horizonDays": 30.0}
	with := func(extra vals) vals {
		v := vals{}
		for k, x := range base {
			v[k] = x
		}
		for k, x := range extra {
			v[k] = x
		}
		return v
	}
	got, err := lookalikeConfigBody(with(vals{"blockWeightsPreset": "cold_start"}))
	if err != nil || got["blockWeightsPreset"] != "cold_start" || got["blockWeights"] != nil {
		t.Fatalf("preset body: %v %v", got, err)
	}
	for _, p := range []string{"balanced", "cold_start", "behaviour", "unique_inventory"} {
		if _, err := lookalikeConfigBody(with(vals{"blockWeightsPreset": p})); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
	if _, err := lookalikeConfigBody(with(vals{"blockWeightsPreset": "custom"})); err == nil {
		t.Error("custom is what GET reports for hand-set weights, never a value to send")
	}
	if _, err := lookalikeConfigBody(with(vals{"blockWeightsPreset": "balanced", "blockWeights": map[string]any{"A": 0.2}})); err == nil || !strings.Contains(err.Error(), "not both") {
		t.Errorf("both: %v", err)
	}
}

func TestLookalikeSeedResourceLifecycle(t *testing.T) {
	c, got := stubAPI(t, map[string]string{
		"POST /api/v1/lookalike/seeds":        `{"id":"sd_1","name":"VIPs"}`,
		"GET /api/v1/lookalike/seeds":         `[{"id":"sd_0"},{"id":"sd_1","name":"VIPs","source":"segment","ref":"seg"}]`,
		"DELETE /api/v1/lookalike/seeds/sd_1": ``,
	})
	r := newLookalikeSeedResource().(*docResource)
	ctx := context.Background()
	v := vals{"name": "VIPs", "source": "segment", "ref": "seg"}
	row, err := r.write(ctx, c, v, nil)
	if err != nil || r.idOf(v, row) != "sd_1" {
		t.Fatalf("create %v %v", row, err)
	}
	if (*got)[0].body.(map[string]any)["ref"] != "seg" {
		t.Fatalf("body %v", (*got)[0].body)
	}
	if _, err := r.write(ctx, c, vals{"name": "x", "source": "csv", "ref": "r"}, nil); err == nil {
		t.Fatal("bad source accepted")
	}
	live, err := r.read(ctx, c, vals{"$id": "sd_1"})
	if err != nil || live["source"] != "segment" {
		t.Fatalf("read %v %v", live, err)
	}
	if gone, _ := r.read(ctx, c, vals{"$id": "sd_9"}); gone != nil {
		t.Fatalf("deleted seed still read: %v", gone)
	}
	if err := r.del(ctx, c, vals{"$id": "sd_1"}); err != nil {
		t.Fatal(err)
	}
}

// A top_percentile seed with an exclude group and block weights, as a plan carries it (JSON text from jsonencode):
// the POST body carries the three write-only fields, and a refresh from the API row (which has normalised
// exclude and blockWeights) leaves them as configured, so the next plan has no diff.
func TestLookalikeSeedResourceWriteOnlyFieldsLifecycle(t *testing.T) {
	c, got := stubAPI(t, map[string]string{
		"POST /api/v1/lookalike/seeds": `{"id":"sd_2","name":"Top","source":"top_percentile",` +
			`"exclude":{"source":"audience","ref":"aud","size":120},"blockWeights":{"A":0.5,"B":1,"C":1},` +
			`"definition":{"metric":"orders","windowDays":365,"percentile":80}}`,
	})
	r := newLookalikeSeedResource().(*docResource)
	text := map[string]string{
		"definition":    `{"metric":"orders","percentile":80}`,
		"exclude":       `{"source":"audience","ref":"aud"}`,
		"block_weights": `{"A":0.5}`,
	}
	attrs := map[string]tftypes.Type{"id": tftypes.String}
	cfg := map[string]tftypes.Value{"id": tftypes.NewValue(tftypes.String, nil)}
	for _, f := range r.fields {
		attrs[f.tf] = tftypes.String
		var x any
		switch {
		case text[f.tf] != "":
			x = text[f.tf]
		case f.tf == "name":
			x = "Top"
		case f.tf == "source":
			x = "top_percentile"
		case f.tf == "unit":
			x = "person"
		}
		cfg[f.tf] = tftypes.NewValue(tftypes.String, x)
	}
	typ := tftypes.Object{AttributeTypes: attrs}
	plan := tftypes.NewValue(typ, cfg)
	v, cur, err := r.apiVals(plan)
	if err != nil {
		t.Fatal(err)
	}
	row, err := r.write(context.Background(), c, v, nil)
	if err != nil {
		t.Fatal(err)
	}
	body := (*got)[0].body.(map[string]any)
	if body["definition"].(map[string]any)["metric"] != "orders" ||
		body["exclude"].(map[string]any)["ref"] != "aud" ||
		body["blockWeights"].(map[string]any)["A"] != 0.5 || body["ref"] != nil {
		t.Fatalf("POST body %v", body)
	}
	for _, fromAPI := range []bool{false, true} {
		st := r.stateFrom(typ, cur, row, r.idOf(v, row), fromAPI)
		if !st.Equal(tftypes.NewValue(typ, withID(cfg, "sd_2"))) {
			t.Fatalf("fromAPI=%v: state differs from config: %v", fromAPI, st)
		}
	}
}

func withID(m map[string]tftypes.Value, id string) map[string]tftypes.Value {
	out := map[string]tftypes.Value{}
	for k, v := range m {
		out[k] = v
	}
	out["id"] = tftypes.NewValue(tftypes.String, id)
	return out
}

func TestLookalikeSeedBodyCarriesDefinitionExcludeAndWeights(t *testing.T) {
	top, err := lookalikeSeedBody(vals{
		"name": "Top", "source": "top_percentile",
		"definition":   map[string]any{"metric": "orders", "percentile": float64(80)},
		"exclude":      map[string]any{"source": "audience", "ref": "aud"},
		"blockWeights": map[string]any{"A": 0.5},
	})
	if err != nil || top["ref"] != nil || top["definition"] == nil || top["exclude"] == nil || top["blockWeights"] == nil {
		t.Fatalf("top_percentile body: %v %v", top, err)
	}
	plain, err := lookalikeSeedBody(vals{"name": "x", "source": "audience", "ref": "aud", "unit": "person"})
	if err != nil || plain["ref"] != "aud" || plain["definition"] != nil || plain["exclude"] != nil {
		t.Fatalf("plain body: %v %v", plain, err)
	}
	for _, bad := range []vals{
		{"name": "x", "source": "top_percentile"},
		{"name": "x", "source": "top_percentile", "ref": "r", "definition": map[string]any{}},
		{"name": "x", "source": "audience"},
		{"name": "x", "source": "audience", "ref": "r", "definition": map[string]any{}},
		{"name": "x", "source": "csv", "ref": "r"},
	} {
		if _, err := lookalikeSeedBody(bad); err == nil {
			t.Errorf("accepted %v", bad)
		}
	}
}

func TestLookalikeResourcesAreRegistered(t *testing.T) {
	names := map[string]bool{}
	for _, f := range (&bivrothaProvider{}).Resources(context.Background()) {
		if d, ok := f().(*docResource); ok {
			names[d.typ] = true
		}
	}
	if !names["lookalike_config"] || !names["lookalike_seed"] {
		t.Fatal("lookalike resources not registered")
	}
}
