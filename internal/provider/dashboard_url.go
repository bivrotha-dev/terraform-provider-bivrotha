package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// dashboardURLAttr is the computed `dashboard_url` attribute every resource with a dashboard page
// exposes: the read-only `dashboardUrl` its API answer carries (OP-33).
func dashboardURLAttr() schema.StringAttribute {
	return computedStr("Absolute dashboard URL of this resource. Read-only.")
}

// dashboardURL is the value to keep in state after an answer. Reads carry the URL; a write answer
// may not, and then the value already in state stays (never unknown after apply, never a change
// Terraform would call inconsistent).
func dashboardURL(cur types.String, row map[string]any) types.String {
	if s := str(row, "dashboardUrl"); !s.IsNull() && s.ValueString() != "" {
		return s
	}
	if cur.IsUnknown() {
		return types.StringNull()
	}
	return cur
}
