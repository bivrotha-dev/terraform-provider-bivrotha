package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// OP-29: the `lock` option decides whether what the provider registers in /config/state is locked
// (a dashboard edit then answers 409 managed_by_code): the configured value, else BIVROTHA_LOCK,
// else on.
func TestLockOption(t *testing.T) {
	cases := []struct {
		name string
		v    types.Bool
		env  string
		want bool
	}{
		{"default is on", types.BoolNull(), "", true},
		{"unknown is on", types.BoolUnknown(), "", true},
		{"env off", types.BoolNull(), "false", false},
		{"env on", types.BoolNull(), "true", true},
		{"env that is not a boolean is ignored", types.BoolNull(), "maybe", true},
		{"configured off beats env on", types.BoolValue(false), "true", false},
		{"configured on beats env off", types.BoolValue(true), "false", true},
	}
	for _, c := range cases {
		if got := lockFrom(c.v, c.env); got != c.want {
			t.Errorf("%s: lockFrom = %v, want %v", c.name, got, c.want)
		}
	}
}

// With the lock on, Create registers the resource as locked with the digest of the JSON it sent and
// Delete releases it; with it off the row is written unlocked, and nothing is left behind on delete.
func TestLockedResourceLifecycle(t *testing.T) {
	for _, lock := range []bool{true, false} {
		srv, calls, _ := stateServer(t)
		c := &Client{BaseURL: srv.URL, Org: "o", Lock: lock, Source: "terraform"}
		d := docCRUD(t, c, newPredictionResource())
		st, _ := schemaOf(t, d)
		resp := resource.CreateResponse{State: st}
		d.Create(context.Background(), resource.CreateRequest{Plan: rawPlan(t, d, map[string]any{"name": "churn"})}, &resp)
		if len(*calls) != 1 {
			t.Fatalf("lock=%v: calls after create: %v (%v)", lock, *calls, resp.Diagnostics)
		}
		body := (*calls)[0].body
		res := body["resources"].([]any)[0].(map[string]any)
		if body["locked"] != lock {
			t.Errorf("lock=%v: locked = %v", lock, body["locked"])
		}
		if s, _ := res["digest"].(string); len(s) != 64 {
			t.Errorf("lock=%v: digest %q is not a sha256", lock, s)
		}
		del := resource.DeleteResponse{State: resp.State}
		d.Delete(context.Background(), resource.DeleteRequest{State: resp.State}, &del)
		if len(*calls) != 2 {
			t.Fatalf("lock=%v: delete made %d state calls, want a release", lock, len(*calls))
		}
		if rel, _ := (*calls)[1].body["released"].([]any); len(rel) != 1 {
			t.Errorf("lock=%v: delete body %v", lock, (*calls)[1].body)
		}
	}
}
