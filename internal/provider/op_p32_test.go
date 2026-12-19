package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// OP-24: destroying bivrotha_member removes the person; the API answers 200 with a summary (older
// servers 204) and both count as removed.
func TestMemberDestroyAcceptsRemovalSummary(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusNoContent} {
		var deleted string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == http.MethodPost && r.URL.Path == "/api/v1/users":
				_, _ = w.Write([]byte(`{"ok":true}`))
			case r.Method == http.MethodGet && r.URL.Path == "/api/v1/users":
				_, _ = w.Write([]byte(`[{"userId":"u1","email":"a@x.test","role":"viewer","propertyId":null}]`))
			case r.Method == http.MethodDelete && r.URL.Path == "/api/v1/users/u1":
				deleted = r.URL.Query().Get("orgId")
				w.WriteHeader(status)
				if status == http.StatusOK {
					_, _ = w.Write([]byte(`{"removed":true,"revokedTokens":2,"revokedSessions":1,"cancelledApprovals":0,"reassigned":{"reports":0,"dashboards":0,"monitors":0,"to":"u2"},"shareLinksKept":0}`))
				}
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		c := &Client{BaseURL: srv.URL, Token: "tok", Org: org}
		m := docCRUD(t, c, newMemberResource())
		st := docCreate(t, m, map[string]any{"email": "a@x.test", "role": "viewer"})
		resp := resource.DeleteResponse{State: st}
		m.Delete(context.Background(), resource.DeleteRequest{State: st}, &resp)
		srv.Close()
		if resp.Diagnostics.HasError() || deleted != org {
			t.Fatalf("status %d: %v (deleted in org %q)", status, resp.Diagnostics, deleted)
		}
	}
}
