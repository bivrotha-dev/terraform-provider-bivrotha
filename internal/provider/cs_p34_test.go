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
)

// accessAPI fakes the service-account and SCIM group-mapping routes with their real shapes (CS-68, CS-71).
type accessAPI struct {
	mu       sync.Mutex
	accounts map[string]map[string]any
	mappings any
	calls    []string
}

func newAccessAPI(t *testing.T) (*accessAPI, *Client) {
	f := &accessAPI{accounts: map[string]map[string]any{}}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return f, &Client{BaseURL: srv.URL, Token: "tok", Org: org}
}

func (f *accessAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p := strings.TrimPrefix(r.URL.Path, "/api/v1/")
	f.calls = append(f.calls, r.Method+" "+p)
	var b map[string]any
	_ = json.NewDecoder(r.Body).Decode(&b)
	reply := func(v any) { _ = json.NewEncoder(w).Encode(v) }
	switch {
	case p == "service-accounts" && r.Method == http.MethodPost:
		row := map[string]any{"id": "sa1", "name": b["name"], "role": b["role"], "propertyId": b["propertyId"],
			"environment": b["environment"], "purposes": b["purposes"], "collaborationId": b["collaborationId"]}
		f.accounts["sa1"] = row
		w.WriteHeader(201)
		reply(row)
	case strings.HasPrefix(p, "service-accounts/"):
		id := strings.TrimPrefix(p, "service-accounts/")
		row, ok := f.accounts[id]
		if !ok {
			w.WriteHeader(404)
			return
		}
		switch r.Method {
		case http.MethodPatch:
			for k, v := range b {
				if k != "orgId" {
					row[k] = v
				}
			}
			reply(row)
		case http.MethodDelete:
			delete(f.accounts, id)
			w.WriteHeader(204)
		default:
			reply(row)
		}
	case p == "scim/group-mappings" && r.Method == http.MethodPut:
		f.mappings = b["groupMappings"]
		reply(map[string]any{"orgId": b["orgId"], "groupMappings": f.mappings})
	case p == "scim/group-mappings":
		reply(map[string]any{"orgId": org, "groupMappings": f.mappings, "knownGroups": []any{}})
	default:
		w.WriteHeader(404)
	}
}

func TestServiceAccountResource(t *testing.T) {
	f, c := newAccessAPI(t)
	d := docCRUD(t, c, newServiceAccountResource())
	st := docCreate(t, d, map[string]any{"name": "ci", "role": "custom:release", "purposes": []any{"analytics"}})
	a := attrs(t, st)
	if a["id"] != "sa1" || f.accounts["sa1"]["role"] != "custom:release" {
		t.Fatalf("create: %v %v", a, f.accounts)
	}
	if got, _ := f.accounts["sa1"]["purposes"].([]any); len(got) != 1 || got[0] != "analytics" {
		t.Fatalf("purposes not sent: %v", f.accounts["sa1"])
	}
	// Narrowing the role patches the account in place (no recreate).
	up := resource.UpdateResponse{State: st}
	d.Update(context.Background(), resource.UpdateRequest{
		Plan:  rawPlan(t, d, map[string]any{"name": "ci", "role": "viewer"}),
		State: st,
	}, &up)
	if up.Diagnostics.HasError() || f.accounts["sa1"]["role"] != "viewer" {
		t.Fatalf("update: %v %v", up.Diagnostics, f.accounts)
	}
	if f.accounts["sa1"]["purposes"] != nil {
		t.Fatalf("a purpose limit removed from the configuration must be cleared: %v", f.accounts["sa1"])
	}
	del := resource.DeleteResponse{State: st}
	d.Delete(context.Background(), resource.DeleteRequest{State: st}, &del)
	if len(f.accounts) != 0 {
		t.Fatalf("not deleted: %v %v", f.calls, del.Diagnostics)
	}
	if _, ok := docRead(t, d, st); ok {
		t.Fatal("a deleted service account must leave the state")
	}
}

func TestScimGroupMappingsResource(t *testing.T) {
	f, c := newAccessAPI(t)
	d := docCRUD(t, c, newScimGroupMappingsResource())
	doc := `[{"group":"Data Team EU","role":"custom:release","propertyId":"p1","environment":"prod"}]`
	st := docCreate(t, d, map[string]any{"group_mappings": doc})
	if attrs(t, st)["id"] != "scim_group_mappings" {
		t.Fatalf("id: %v", attrs(t, st))
	}
	list, _ := f.mappings.([]any)
	if len(list) != 1 || list[0].(map[string]any)["group"] != "Data Team EU" {
		t.Fatalf("mapping not sent: %v", f.mappings)
	}
	// Someone edits the list elsewhere: read shows the drift, equal JSON keeps its text.
	st2, ok := docRead(t, d, st)
	if !ok || attrs(t, st2)["group_mappings"] != doc {
		t.Fatalf("read: %v", attrs(t, st2))
	}
	f.mappings = []any{}
	st3, _ := docRead(t, d, st)
	if attrs(t, st3)["group_mappings"] == doc {
		t.Fatal("drift must show")
	}
}

func TestMemberTakesGrantLimits(t *testing.T) {
	names := map[string]bool{}
	for _, fld := range newMemberResource().(*docResource).fields {
		names[fld.tf] = true
	}
	for _, n := range []string{"purposes", "collaboration_id"} {
		if !names[n] {
			t.Errorf("member lacks %s", n)
		}
	}
}
