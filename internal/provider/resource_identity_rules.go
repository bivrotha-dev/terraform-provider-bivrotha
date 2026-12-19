package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newIdentityRulesResource() resource.Resource {
	return &docResource{
		typ:        "identity_rules",
		desc:       "The org's identity resolution rules (one per org). Each change saves a new version for future observations.",
		deleteNote: "Identity rules cannot be deleted; the last version stays active.",
		fields: []field{
			{tf: "priority", api: "priority", kind: kStrings, required: true, desc: "Methods in priority order: network_handoff, contact_token, tenant_contact (same email or phone inside this organization; off until listed), account_id, external_id, property_id."},
			{tf: "limits", api: "limits", kind: kJSON, def: "{}", desc: "Per-method link limits as a JSON object (keys: network_handoff, contact_token, account_id, property_id), plus account_id_per_property_id (1 to 20): how many different accounts one anonymous id may be seen with before it is treated as a shared device. Also accounts_per_property_id: the most distinct accounts one anonymous id may be linked to before a further account is a conflict, not a link."},
			{tf: "shared_device_weight", api: "sharedDeviceWeight", kind: kNumber, def: float64(0.5), desc: "How much an anonymous event from a device that carried more than one account counts, 0 to 1 (default 0.5; 1 turns the discount off)."},
		},
		id: func(vals) string { return "identity_rules" },
		read: func(ctx context.Context, c *Client, _ vals) (vals, error) {
			var r struct {
				Rules vals `json:"rules"`
			}
			if err := c.Do(ctx, http.MethodGet, "identity/rules", nil, nil, &r); err != nil {
				return nil, err
			}
			return r.Rules, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			limits := v["limits"]
			if limits == nil {
				limits = vals{}
			}
			body := vals{"priority": v["priority"], "limits": limits}
			if w := v["sharedDeviceWeight"]; w != nil {
				body["sharedDeviceWeight"] = w
			}
			return nil, c.Do(ctx, http.MethodPost, "identity/rules", nil, body, nil)
		},
	}
}
