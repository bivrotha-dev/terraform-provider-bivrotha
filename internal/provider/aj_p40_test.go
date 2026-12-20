package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
)

// AJ-98: the configuration is the whole truth: nothing configured is no rules and the default code
// parameters, so removing an argument restores the default.
func TestAttributionSettingsBodyIsTheWholeTruth(t *testing.T) {
	got := attributionSettingsBody(vals{})
	if !reflect.DeepEqual(got["channelRules"], []any{}) || !reflect.DeepEqual(got["codeParams"], defaultCodeParams) {
		t.Fatalf("empty: %v", got)
	}
	rules := []any{map[string]any{"channel": "Community", "when": map[string]any{"referrerHost": []any{"example-chat.com"}}}}
	got = attributionSettingsBody(vals{"channelRules": rules, "codeParams": []any{"promo"}})
	if !reflect.DeepEqual(got["channelRules"], rules) || !reflect.DeepEqual(got["codeParams"], []any{"promo"}) {
		t.Fatalf("set: %v", got)
	}
}

func TestAttributionSettingsIsOnePerOrgAndWritesThenReads(t *testing.T) {
	var sent map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			sent = map[string]any{}
			_ = json.NewDecoder(r.Body).Decode(&sent)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"channelRules": []any{},
			"codeParams":   []any{"ref"},
			"updatedAt":    nil,
		})
	}))
	t.Cleanup(srv.Close)
	c := &Client{BaseURL: srv.URL, Token: "tok", Org: "o1"}
	r := newAttributionSettingsResource().(*docResource)
	if r.id(vals{}) != "attribution_settings" || len(r.fromID("attribution_settings")) != 0 {
		t.Fatal("the resource is a singleton")
	}
	row, err := r.write(context.Background(), c, vals{"codeParams": []any{"ref"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(sent["codeParams"], []any{"ref"}) || !reflect.DeepEqual(row["codeParams"], []any{"ref"}) {
		t.Fatalf("sent %v read %v", sent, row)
	}
	if err := r.del(context.Background(), c, vals{}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(sent["codeParams"], defaultCodeParams) {
		t.Fatalf("destroy restores the default parameters: %v", sent)
	}
}
