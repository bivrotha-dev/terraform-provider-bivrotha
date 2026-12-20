package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// MK-77, MK-112: bivrotha_connector_source takes preset (mapping read from the catalog) and
// subject_metadata_key (a mapping key); the keys of mapping win.
func TestConnectorSourcePresetAndSubjectMetadataKey(t *testing.T) {
	var posted map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/integrations":
			_, _ = w.Write([]byte(`[{"id":"stripe"},{"id":"acme","mapping":{"event_name":"$.type","subject":"$.id"}}]`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/connectors":
			_ = json.NewDecoder(r.Body).Decode(&posted)
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{}`))
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
	}))
	defer srv.Close()
	res := newConnectorSourceResource().(*docResource)
	c := &Client{BaseURL: srv.URL, Org: "o1", HTTP: srv.Client()}
	base := func() vals {
		return vals{"connector": "generic", "sourceKey": "s", "propertyId": "p", "secret": "x"}
	}

	v := base()
	v["preset"] = "acme"
	v["subjectMetadataKey"] = "uid"
	v["mapping"] = map[string]any{"subject": "$.user"}
	if _, err := res.write(context.Background(), c, v, nil); err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"event_name": "$.type", "subject": "$.user", "preset": "acme", "subject_metadata_key": "uid"}
	if !reflect.DeepEqual(posted["mapping"], want) {
		t.Fatalf("mapping %v", posted["mapping"])
	}
	if _, has := posted["preset"]; has || posted["orgId"] != "o1" {
		t.Fatalf("preset and subjectMetadataKey are mapping keys, not body fields: %v", posted)
	}

	posted = nil
	v = base()
	v["connector"] = "stripe"
	v["subjectMetadataKey"] = "uid"
	if _, err := res.write(context.Background(), c, v, nil); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(posted["mapping"], map[string]any{"subject_metadata_key": "uid"}) {
		t.Fatalf("mapping %v", posted["mapping"])
	}

	// an id that is not a webhook preset writes nothing
	posted = nil
	v = base()
	v["preset"] = "stripe"
	if _, err := res.write(context.Background(), c, v, nil); err == nil || posted != nil {
		t.Fatalf("a catalog entry without a mapping is not a preset: %v %v", err, posted)
	}
}
