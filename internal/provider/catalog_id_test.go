package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestSameCatalogID(t *testing.T) {
	for _, c := range []struct{ configured, canonical, want string }{
		{"alpha", "crm.alpha", "alpha"},
		{"crm.alpha", "crm.alpha", "crm.alpha"},
		{" Alpha ", "crm.alpha", " Alpha "},
		{"suite.beta", "envelope.beta", "suite.beta"},
		{"beta", "envelope.beta", "beta"},
		{"suite.beta", "crm.beta", "crm.beta"},
		{"gamma", "crm.alpha", "crm.alpha"},
		{"", "crm.alpha", "crm.alpha"},
	} {
		cfg := types.StringValue(c.configured)
		if c.configured == "" {
			cfg = types.StringNull()
		}
		if got := sameCatalogID(cfg, types.StringValue(c.canonical)).ValueString(); got != c.want {
			t.Errorf("configured %q, canonical %q: got %q, want %q", c.configured, c.canonical, got, c.want)
		}
	}
}
