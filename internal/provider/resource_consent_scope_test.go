package provider

import (
	"context"
	"testing"
)

func TestConsentScopeResourceIsRegistered(t *testing.T) {
	for _, f := range (&bivrothaProvider{}).Resources(context.Background()) {
		if d, ok := f().(*docResource); ok && d.typ == "consent_scope" {
			if len(d.fields) != 1 || d.fields[0].api != "defaultScope" || !d.fields[0].required {
				t.Fatalf("fields = %+v", d.fields)
			}
			return
		}
	}
	t.Fatal("consent_scope not registered")
}
