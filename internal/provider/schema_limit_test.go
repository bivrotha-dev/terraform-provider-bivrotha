package provider

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

// EV-Q7: the schema resource writes through PUT /schemas, the one write path that holds a new
// custom schema to the plan's limit, and shows the 402 as the apply error.
func TestSchemaResourceWritesThroughThePlanLimit(t *testing.T) {
	var method, path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.Path
		w.WriteHeader(http.StatusPaymentRequired)
		_, _ = w.Write([]byte(`{"error":"plan_limit_reached","message":"the free plan allows 5 custom schemas; this would be number 6","limit":5,"used":5}`))
	}))
	t.Cleanup(srv.Close)
	r := &schemaResource{base{c: &Client{BaseURL: srv.URL, Token: "tok", Org: "o1"}}}
	m := &schemaModel{
		EventName:      types.StringValue("wishlist_shared"),
		JSONSchema:     types.StringValue(`{"type":"object"}`),
		DefaultSharing: types.StringValue("private"),
	}
	err := r.put(context.Background(), m)
	if method != http.MethodPut || !strings.HasSuffix(path, "/schemas") {
		t.Fatalf("wrote %s %s", method, path)
	}
	if err == nil || !strings.Contains(err.Error(), "plan_limit_reached") {
		t.Fatalf("error: %v", err)
	}
}
