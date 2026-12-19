package provider

import (
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// audienceWarnings turns the `warnings` a saved audience answers into Terraform warning
// diagnostics (AJ-14): a name in the definition that matches nothing the org has, with the closest
// real name. Nothing else in the answer (matches_most_profiles has no name) is reported, and a
// warning never fails the apply.
func audienceWarnings(row map[string]any) diag.Diagnostics {
	var out diag.Diagnostics
	list, _ := row["warnings"].([]any)
	for _, w := range list {
		m, ok := w.(map[string]any)
		if !ok {
			continue
		}
		name, _ := m["name"].(string)
		code, _ := m["code"].(string)
		if name == "" || code == "" {
			continue
		}
		path, _ := m["path"].(string)
		detail := fmt.Sprintf("%s: %s %s", path, code, name)
		if s, _ := m["suggestion"].(string); s != "" {
			detail += fmt.Sprintf(" (did you mean %s?)", s)
		}
		if msg, _ := m["message"].(string); msg != "" {
			detail = msg + "\n" + detail
		}
		out.AddWarning("Audience definition: a name matches nothing", detail)
	}
	return out
}
