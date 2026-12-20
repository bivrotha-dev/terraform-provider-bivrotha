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
		_ = json.NewEncoder(w).Encode([]any{map[string]any{"id": "j1", "name": "vip", "status": "live", "version": 1, "definition": f.def}})
	case strings.HasSuffix(p, "/publish") && b["definition"] != nil:
		f.def = journeyCamel(b["definition"])
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "j1", "version": 1})
	default:
		_ = json.NewEncoder(w).Encode(map[string]any{})
	}
}

// AJ-52, AJ-46: a cap list and the new send fields are renamed too, and the names of destinations
// (the keys of destination_channels) are data and stay as written.
func TestJourneyCamelCapListAndSendPaths(t *testing.T) {
	const def = `{"entry":{"type":"event","name":"e"},"start":"m","priority":70,` +
		`"quiet_hours":{"start_hour":21,"end_hour":8,"tz":"profile","fallback_tz":"Europe/London"},` +
		`"frequency_cap":[{"max":1,"per_secs":60,"channel":"sms"},{"max":2,"per_secs":90,"category":"promo"}],` +
		`"steps":{"m":{"type":"send","destinations":["push_d"],"destination_channels":{"push_d":"push"},` +
		`"on_fail":"x","await_secs":60,"send_at":"best_hour","template":"t","purpose":"advertising","next":"x"},` +
		`"x":{"type":"exit"}}}`
	got := journeyCamel(parse(t, def)).(map[string]any)
	caps := got["frequencyCap"].([]any)
	if len(caps) != 2 || caps[0].(map[string]any)["perSecs"] != float64(60) {
		t.Fatalf("cap list: %v", got["frequencyCap"])
	}
	if got["quietHours"].(map[string]any)["fallbackTz"] != "Europe/London" {
		t.Fatalf("quiet hours: %v", got["quietHours"])
	}
	m := got["steps"].(map[string]any)["m"].(map[string]any)
	if m["onFail"] != "x" || m["awaitSecs"] != float64(60) || m["sendAt"] != "best_hour" {
		t.Fatalf("send: %v", m)
	}
	if !reflect.DeepEqual(m["destinationChannels"], map[string]any{"push_d": "push"}) {
		t.Fatalf("destination names are data: %v", m["destinationChannels"])
	}
	if !reflect.DeepEqual(journeyCamel(got), got) {
		t.Fatal("camelCase is not stable")
	}
}

// RC-92, RC-110: a send's recommend block and lookalike send_at are renamed, so either spelling plans nothing.
func TestJourneyCamelRecommendBlockAndLookalikeSendAt(t *testing.T) {
	const def = `{"entry":{"type":"event","name":"e"},"start":"m","steps":{"m":{"type":"send",` +
		`"destination":"email","send_at":{"lookalike":"best_send_hour","fallback_hour":9},` +
		`"recommend":{"slot":"digest","limit":6,"min_items":3,"skip_if_not_personal":true,"item_id":"$trigger"},` +
		`"template":"t","purpose":"advertising","next":"x"},"x":{"type":"exit"}}}`
	m := journeyCamel(parse(t, def)).(map[string]any)["steps"].(map[string]any)["m"].(map[string]any)
	if !reflect.DeepEqual(m["sendAt"], map[string]any{"lookalike": "best_send_hour", "fallbackHour": float64(9)}) {
		t.Fatalf("sendAt: %v", m["sendAt"])
	}
	want := map[string]any{"slot": "digest", "limit": float64(6), "minItems": float64(3), "skipIfNotPersonal": true, "itemId": "$trigger"}
	if !reflect.DeepEqual(m["recommend"], want) {
		t.Fatalf("recommend: %v", m["recommend"])
	}
}

func TestJourneyResourceSpelling(t *testing.T) {
	f := &journeyAPI{}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	d := docCRUD(t, &Client{BaseURL: srv.URL, Token: "tok", Org: org}, newJourneyResource())

	st := docCreate(t, d, map[string]any{"name": "vip", "status": "live", "definition": snakeJourney})
	want := []string{"POST journeys?case=", "POST journeys/j1/publish?case=", "POST journeys/j1/status?case=",
		"GET journeys?case=camel", "PUT config/state?case="} // DX-71: the journey is then registered as managed
	if !reflect.DeepEqual(f.calls, want) {
		t.Fatalf("create must publish through /publish and /status: %v", f.calls)
	}
	if attrs(t, st)["version"] != float64(1) {
		t.Fatalf("the computed version is read after the publish: %v", attrs(t, st)["version"])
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
	if len(f.calls) != 2 || f.calls[0] != "POST journeys/j1/status?case=" || f.calls[1] != "PUT config/state?case=" {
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

func TestJourneyCamelGoal(t *testing.T) {
	got := journeyCamel(parse(t, `{"goal":{"event":"purchase","window_secs":3600,"value_attr":"total","where":{"plan_type":"pro"}},"exit_on_goal":true}`)).(map[string]any)
	g := got["goal"].(map[string]any)
	if g["windowSecs"] != float64(3600) || g["valueAttr"] != "total" || got["exitOnGoal"] != true {
		t.Fatalf("goal: %v", got)
	}
	if g["where"].(map[string]any)["plan_type"] != "pro" {
		t.Fatalf("where is data and keeps its keys: %v", g["where"])
	}
}
