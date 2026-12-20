package provider

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// OP-27: a team is created with its people, a grant is added with the org in the body, and the
// grant is found again by id.
func TestTeamAndGrantRoundTrip(t *testing.T) {
	var mu sync.Mutex
	var calls []string
	var bodies []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		raw, _ := io.ReadAll(r.Body)
		var b map[string]any
		_ = json.Unmarshal(raw, &b)
		calls = append(calls, r.Method+" "+r.URL.Path)
		bodies = append(bodies, b)
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/teams":
			_, _ = w.Write([]byte(`{"id":"t1","name":"growth","members":[],"grants":[]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/teams/t1/members":
			_, _ = w.Write([]byte(`{"userId":"u1","email":"a@x.test"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/teams/t1":
			_, _ = w.Write([]byte(`{"id":"t1","name":"growth","members":[{"userId":"u1","email":"a@x.test"}],"grants":[]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/teams/t1/grants":
			_, _ = w.Write([]byte(`{"id":"g1","role":"developer","propertyId":null,"environment":"dev","source":"manual"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/teams/t1/grants":
			_, _ = w.Write([]byte(`[{"id":"g1","role":"developer","propertyId":null,"environment":"dev","source":"manual"}]`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, Token: "tok", Org: org}

	team := docCRUD(t, c, newTeamResource())
	st := docCreate(t, team, map[string]any{"name": "growth", "member_user_ids": []any{"u1"}})
	if a := attrs(t, st); a["id"] != "t1" {
		t.Fatalf("team id = %v", a["id"])
	}
	if bodies[0]["orgId"] != org || bodies[0]["name"] != "growth" {
		t.Fatalf("create body = %v", bodies[0])
	}
	if !strings.Contains(strings.Join(calls, ","), "POST /api/v1/teams/t1/members") {
		t.Fatalf("members were not added: %v", calls)
	}

	grant := docCRUD(t, c, newTeamGrantResource())
	gst := docCreate(t, grant, map[string]any{"team_id": "t1", "role": "developer", "environment": "dev"})
	if a := attrs(t, gst); a["id"] != "t1/g1" {
		t.Fatalf("grant id = %v", a["id"])
	}
	last := bodies[len(bodies)-1]
	if last["orgId"] != org || last["role"] != "developer" || last["environment"] != "dev" {
		t.Fatalf("grant body = %v", last)
	}
	if _, ok := docRead(t, grant, gst); !ok {
		t.Fatal("the grant is not found again by id")
	}
}

func TestTeamGrantIDRoundTrips(t *testing.T) {
	r := newTeamGrantResource().(*docResource)
	id := r.id(vals{"teamId": "t1", "id": "g1"})
	if got := r.fromID(id); got["teamId"] != "t1" || got["id"] != "g1" {
		t.Fatalf("fromID(%q) = %v", id, got)
	}
}
