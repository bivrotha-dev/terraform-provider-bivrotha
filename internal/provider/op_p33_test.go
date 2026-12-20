package provider

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// OP-97: a limit left out of the configuration is sent as null so it is cleared, an unset allow list as [].
func TestOrgPolicyBodyClearsWhatIsNotConfigured(t *testing.T) {
	got := orgPolicyBody("o1", vals{"requireMfa": true, "sessionMaxHours": float64(8), "ssoTokenPolicy": "deny"})
	want := vals{
		"orgId": "o1", "requireMfa": true, "ssoTokenPolicy": "deny", "sessionMaxHours": float64(8),
		"sessionIdleMinutes": nil, "maxKeyLifetimeDays": nil, "maxTokenLifetimeDays": nil,
		"allowedIps": []any{},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v want %v", got, want)
	}
}

func TestOrgPolicyIsWrittenToSecurityPolicy(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/security-policy" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Method == http.MethodPut {
			b, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(b, &body)
		}
		_, _ = w.Write([]byte(`{"orgId":"` + org + `","requireMfa":true,"sessionMaxHours":8,"sessionIdleMinutes":null,"maxKeyLifetimeDays":null,"maxTokenLifetimeDays":null,"allowedIps":[],"ssoTokenPolicy":"allow"}`))
	}))
	defer srv.Close()
	c := &Client{BaseURL: srv.URL, Token: "tok", Org: org}
	d := docCRUD(t, c, newOrgPolicyResource())
	docCreate(t, d, map[string]any{"require_mfa": true, "session_max_hours": float64(8)})
	if body["requireMfa"] != true || body["sessionMaxHours"] != float64(8) || body["orgId"] != org {
		t.Fatalf("body %v", body)
	}
}
