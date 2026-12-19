package provider

import (
	"strings"
	"testing"
)

// The vectors of sdk/conformance.json `credentialPrefix`, client = management.
func TestCheckToken(t *testing.T) {
	for _, tok := range []string{"bvk_topsecret", "bvp_x"} {
		err := checkToken(tok)
		if err == nil || !strings.Contains(err.Error(), "not_a_management_token") {
			t.Fatalf("%s: want not_a_management_token, got %v", tok[:4], err)
		}
		if strings.Contains(err.Error(), "topsecret") {
			t.Fatal("the error holds the token")
		}
	}
	for _, tok := range []string{"bvpat_x", "eyJhbGciOi.x.y", ""} {
		if err := checkToken(tok); err != nil {
			t.Fatalf("%q: %v", tok, err)
		}
	}
}
