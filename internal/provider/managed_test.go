package provider

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// DX-71: the keys the provider registers are the ones `bivrotha apply` records. The fixture is generated
// from sdk/cli/src/apply/kinds (node tools/sdk-gen/config-keys.mjs) for one sample item.
func TestManagedKeysMatchTheCLI(t *testing.T) {
	raw, err := os.ReadFile("testdata/config_keys.json")
	if err != nil {
		t.Fatal(err)
	}
	var want map[string]string
	if err := json.Unmarshal(raw, &want); err != nil {
		t.Fatal(err)
	}
	// the sample of tools/sdk-gen/config-keys.mjs, under the API's field names
	sample := vals{"name": "NAME", "propertyId": "PROP", "connector": "CONN", "sourceKey": "SRC",
		"catalog": "CAT", "url": "URL", "email": "EMAIL", "hostname": "NAME", "key": "NAME", "eventName": "NAME", "category": "NAME", "term": "NAME"}
	for typ, mk := range managedKinds {
		w, ok := want[mk.kind]
		if !ok {
			t.Errorf("%s: kind %q is not a config kind", typ, mk.kind)
			continue
		}
		if got := mk.key(sample); got != w {
			t.Errorf("%s (%s): key %q, the CLI records %q", typ, mk.kind, got, w)
		}
	}
	if got := schemaKey("PROP", "NAME"); got != want["schemas"] {
		t.Errorf("schemas: key %q, the CLI records %q", got, want["schemas"])
	}
	if got := schemaKey("", "NAME"); got != "org/NAME" {
		t.Errorf("an org-wide schema is keyed org/<event>: %q", got)
	}
}

// Every managedKinds entry names a resource of this package (a typ: "<name>" in resource_<name>.go).
func TestManagedKindsNameRealResources(t *testing.T) {
	files, _ := filepath.Glob("resource_*.go")
	var src strings.Builder
	for _, f := range files {
		b, _ := os.ReadFile(f)
		src.Write(b)
	}
	for typ := range managedKinds {
		if !strings.Contains(src.String(), `typ:`) || !regexp.MustCompile(`typ:\s+"`+typ+`"`).MatchString(src.String()) {
			t.Errorf("managedKinds has %q, which is not a resource", typ)
		}
	}
}

type stateCall struct{ body map[string]any }

func stateServer(t *testing.T) (*httptest.Server, *[]stateCall, *[]string) {
	var calls []stateCall
	var heads []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		if strings.HasSuffix(r.URL.Path, "/config/state") {
			var m map[string]any
			_ = json.Unmarshal(b, &m)
			calls = append(calls, stateCall{m})
			heads = append(heads, r.Header.Get("x-config-apply"))
			_, _ = w.Write([]byte(`{}`))
			return
		}
		_, _ = w.Write([]byte(`[]`))
	}))
	t.Cleanup(srv.Close)
	return srv, &calls, &heads
}

func TestMarkAndReleaseBodies(t *testing.T) {
	srv, calls, heads := stateServer(t)
	c := &Client{BaseURL: srv.URL, Lock: true, Source: "pulumi:stack"}
	ctx := context.Background()
	if err := c.markManaged(ctx, "audiences", "vip", vals{"name": "vip"}); err != nil {
		t.Fatal(err)
	}
	if err := c.releaseManaged(ctx, "audiences", "vip"); err != nil {
		t.Fatal(err)
	}
	m := (*calls)[0].body
	res := m["resources"].([]any)[0].(map[string]any)
	if m["source"] != "pulumi:stack" || m["locked"] != true || res["kind"] != "audiences" || res["name"] != "vip" ||
		len(res["digest"].(string)) != 64 || len(m["changes"].([]any)) != 0 {
		t.Fatalf("mark body: %v", m)
	}
	r := (*calls)[1].body
	if len(r["resources"].([]any)) != 0 || !reflect.DeepEqual(r["released"], []any{map[string]any{"kind": "audiences", "name": "vip"}}) {
		t.Fatalf("release body: %v", r)
	}
	if !reflect.DeepEqual(*heads, []string{"pulumi", "pulumi"}) {
		t.Fatalf("x-config-apply names the tool: %v", *heads)
	}
	if digestOf(vals{"a": 1, "b": 2}) != digestOf(vals{"b": 2, "a": 1}) {
		t.Fatal("the digest does not depend on key order")
	}
}

func TestMarkIgnoresAnOlderServer(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	c := &Client{BaseURL: srv.URL}
	if err := c.markManaged(context.Background(), "audiences", "p/x", nil); err != nil {
		t.Fatalf("404 is ignored: %v", err)
	}
	if err := c.releaseManaged(context.Background(), "audiences", "p/x"); err != nil {
		t.Fatalf("404 is ignored: %v", err)
	}
}

func TestToolOfSource(t *testing.T) {
	for src, want := range map[string]string{"": "terraform", "terraform": "terraform", "pulumi:prod": "pulumi", "ci": "terraform"} {
		if got := (&Client{Source: src}).tool(); got != want {
			t.Errorf("%q: %q, want %q", src, got, want)
		}
	}
}

// Create registers the resource with the provider's source and lock; Delete releases it.
func TestDocResourceMarksAndReleases(t *testing.T) {
	srv, calls, _ := stateServer(t)
	c := &Client{BaseURL: srv.URL, Org: "o", Lock: true, Source: "terraform"}
	d := docCRUD(t, c, newPredictionResource())
	st, _ := schemaOf(t, d)
	resp := resource.CreateResponse{State: st}
	d.Create(context.Background(), resource.CreateRequest{Plan: rawPlan(t, d, map[string]any{"name": "churn"})}, &resp)
	if len(*calls) != 1 {
		t.Fatalf("calls after create: %v (%v)", *calls, resp.Diagnostics)
	}
	res := (*calls)[0].body["resources"].([]any)[0].(map[string]any)
	if res["kind"] != "predictions" || res["name"] != "churn" || (*calls)[0].body["source"] != "terraform" || (*calls)[0].body["locked"] != true {
		t.Fatalf("create body: %v", (*calls)[0].body)
	}
	del := resource.DeleteResponse{State: resp.State}
	d.Delete(context.Background(), resource.DeleteRequest{State: resp.State}, &del)
	if len(*calls) != 2 || !reflect.DeepEqual((*calls)[1].body["released"], []any{map[string]any{"kind": "predictions", "name": "churn"}}) {
		t.Fatalf("delete body: %v (%v)", *calls, del.Diagnostics)
	}
}

// lock = false registers the resource without locking it.
func TestUnlockedProviderRegistersUnlocked(t *testing.T) {
	srv, calls, _ := stateServer(t)
	c := &Client{BaseURL: srv.URL, Lock: false, Source: "terraform"}
	if err := c.markManaged(context.Background(), "audiences", "p/x", nil); err != nil {
		t.Fatal(err)
	}
	if (*calls)[0].body["locked"] != false {
		t.Fatalf("%v", (*calls)[0].body)
	}
}

// A hand-written resource registers on create and update and releases on destroy.
func TestHandWrittenResourceMarksAndReleases(t *testing.T) {
	f, c := newFake(t)
	c.Lock, c.Source = true, "terraform"
	h := newCRUD(t, c, newTransformationResource().(resource.ResourceWithImportState))
	model := transformationModel{ID: types.StringUnknown(), Name: s("strip"), EventName: s("*"), Kind: s("dsl"),
		Spec: s(`{"ops":[]}`), Source: s(""), PropertyIDs: strSet(), Sources: strSet(), Connectors: strSet(),
		Order: types.Int64Value(10), Version: types.Int64Unknown()}
	st := h.create(model)
	if len(f.state) != 1 {
		t.Fatalf("state calls after create: %v", f.state)
	}
	res := f.state[0]["resources"].([]any)[0].(map[string]any)
	if res["kind"] != "transformations" || res["name"] != "strip" || f.state[0]["source"] != "terraform" || f.state[0]["locked"] != true {
		t.Fatalf("create body: %v", f.state[0])
	}
	h.del(st)
	if len(f.state) != 2 || !reflect.DeepEqual(f.state[1]["released"], []any{map[string]any{"kind": "transformations", "name": "strip"}}) {
		t.Fatalf("delete body: %v", f.state)
	}
}

// A rename releases the row of the old name, so it is not left locked for good.
func TestRenameReleasesOldName(t *testing.T) {
	f, c := newFake(t)
	c.Lock, c.Source = true, "terraform"
	h := newCRUD(t, c, newSourceResource().(resource.ResourceWithImportState))
	st := h.create(sourceModel{ID: types.StringUnknown(), Name: s("site"), PropertyID: types.StringNull(), Tags: strSet(),
		Prefix: types.StringUnknown(), WriteKey: types.StringUnknown(), Origins: types.SetNull(types.StringType), AppIDs: types.SetNull(types.StringType), AllowedIPs: types.SetNull(types.StringType), Paused: types.BoolValue(false),
		AllowedEvents: strSet(), SchemaMode: s("reject"), RatePerSecond: types.Int64Value(25),
		TestMode: types.BoolValue(false), SkewCorrection: types.BoolValue(false)})
	m := get[sourceModel](t, st)
	m.Name = s("site2")
	h.update(st, m)
	n := len(f.state)
	rel, _ := f.state[n-2]["released"].([]any)
	last := f.state[n-1]["resources"].([]any)[0].(map[string]any)
	if !reflect.DeepEqual(rel, []any{map[string]any{"kind": "sources", "name": "site"}}) || last["name"] != "site2" {
		t.Fatalf("rename: %v", f.state)
	}
}
