package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

const snakeJourney = `{"entry":{"type":"segment","segment_id":"vip"},"start":"w","reentry_secs":60,` +
	`"steps":{"w":{"type":"wait_event","event":"purchase","timeout_secs":3600,"on_event":"x","on_timeout":"x"},` +
	`"x":{"type":"branch","cond":{"type":"feature","key":"plan","equals":{"min_value":1}},"if_true":"y","if_false":"y"},` +
	`"y":{"type":"exit"}}}`

func parse(t *testing.T, s string) any {
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestJourneyCamel(t *testing.T) {
	got := journeyCamel(parse(t, snakeJourney)).(map[string]any)
	if got["reentrySecs"] != float64(60) || got["reentry_secs"] != nil {
		t.Fatalf("top level: %v", got)
	}
	if got["entry"].(map[string]any)["segmentId"] != "vip" {
		t.Fatalf("entry: %v", got["entry"])
	}
	steps := got["steps"].(map[string]any)
	w := steps["w"].(map[string]any)
	if w["timeoutSecs"] != float64(3600) || w["onEvent"] != "x" || w["onTimeout"] != "x" {
		t.Fatalf("wait_event: %v", w)
	}
	cond := steps["x"].(map[string]any)["cond"].(map[string]any)
	if steps["x"].(map[string]any)["ifTrue"] != "y" || !reflect.DeepEqual(cond["equals"], map[string]any{"min_value": float64(1)}) {
		t.Fatalf("branch keeps its values: %v", steps["x"])
	}
	// camelCase in, the same out; a snake_case key beats its camelCase twin
	if !reflect.DeepEqual(journeyCamel(got), got) {
		t.Fatal("camelCase is not stable")
	}
	if m := journeyCamel(map[string]any{"reentry_secs": 5.0, "reentrySecs": 9.0}).(map[string]any); m["reentrySecs"] != 5.0 {
		t.Fatalf("snake wins: %v", m)
	}
}

// journeyAPI answers GET /journeys in camelCase and records the writes.
type journeyAPI struct {
	mu    sync.Mutex
	def   any // the definition as the API holds it, camelCase
	calls []string
}

func (f *journeyAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p := strings.TrimPrefix(r.URL.Path, "/api/v1/")
	f.calls = append(f.calls, r.Method+" "+p+"?case="+r.URL.Query().Get("case"))
	var b map[string]any
	_ = json.NewDecoder(r.Body).Decode(&b)
	switch {
	case p == "journeys" && r.Method == http.MethodPost:
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "j1"})
	case p == "journeys":
		_ = json.NewEncoder(w).Encode([]any{map[string]any{"id": "j1", "name": "vip", "status": "live", "definition": f.def}})
	case strings.HasSuffix(p, "/publish") && b["definition"] != nil:
		f.def = journeyCamel(b["definition"])
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "j1", "version": 1})
	default:
		_ = json.NewEncoder(w).Encode(map[string]any{})
	}
}

func TestJourneyResourceSpelling(t *testing.T) {
	f := &journeyAPI{}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	d := docCRUD(t, &Client{BaseURL: srv.URL, Token: "tok", Org: org}, newJourneyResource())

	st := docCreate(t, d, map[string]any{"name": "vip", "status": "live", "definition": snakeJourney})
	want := []string{"POST journeys?case=", "POST journeys/j1/publish?case=", "POST journeys/j1/status?case="}
	if !reflect.DeepEqual(f.calls, want) {
		t.Fatalf("create must publish through /publish and /status: %v", f.calls)
	}

	// The API holds camelCase; the state keeps the file's snake_case text, so nothing drifts.
	f.calls = nil
	st, ok := docRead(t, d, st)
	if !ok || attrs(t, st)["definition"] != snakeJourney {
		t.Fatalf("read changed an equal definition: %v", attrs(t, st)["definition"])
	}
	if len(f.calls) != 1 || f.calls[0] != "GET journeys?case=camel" {
		t.Fatalf("read asks for camelCase: %v", f.calls)
	}

	// A real change on the API side shows up, in camelCase.
	f.def = journeyCamel(parse(t, strings.Replace(snakeJourney, `"reentry_secs":60`, `"reentry_secs":120`, 1)))
	st, _ = docRead(t, d, st)
	var got map[string]any
	if err := json.Unmarshal([]byte(attrs(t, st)["definition"].(string)), &got); err != nil || got["reentrySecs"] != float64(120) {
		t.Fatalf("drift not shown: %v %v", attrs(t, st)["definition"], err)
	}

	// Destroy pauses through /status.
	f.calls = nil
	resp := resource.DeleteResponse{State: st}
	d.Delete(context.Background(), resource.DeleteRequest{State: st}, &resp)
	if len(f.calls) != 1 || f.calls[0] != "POST journeys/j1/status?case=" {
		t.Fatalf("destroy: %v", f.calls)
	}
}

// AJ-35, AJ-36: exitOn entries and the earlier spelling of the leave-the-audience flag compare equal.
func TestJourneyCamelKeyedExitOn(t *testing.T) {
	got := journeyCamel(parse(t, `{"entry":{"type":"event","name":"s","enrol_key":"item_id"},`+
		`"exit_on":["a",{"event":"purchase","key_path":"listing_id"},{"event":"u","any_key":true}],"exit_on_audience_exit":true}`)).(map[string]any)
	want := parse(t, `{"entry":{"type":"event","name":"s","enrolKey":"item_id"},`+
		`"exitOn":["a",{"event":"purchase","keyPath":"listing_id"},{"event":"u","anyKey":true}],"exitWhenNotMember":true}`)
	if !reflect.DeepEqual(any(got), want) {
		t.Fatalf("got %v want %v", got, want)
	}
}
