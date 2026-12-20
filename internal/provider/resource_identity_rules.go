package provider

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newIdentityRulesResource() resource.Resource {
	return &docResource{
		typ:        "identity_rules",
		desc:       "The org's identity resolution rules (one per org), or with property_id one property's own rules (one per property; a property without them follows the org). Each change saves a new version for future observations.",
		deleteNote: "The org's identity rules cannot be deleted; the last version stays active. A property's own rules are removed: it follows the org's rules again.",
		fields: []field{
			{tf: "priority", api: "priority", kind: kStrings, required: true, desc: "Methods in priority order: network_handoff, contact_token, tenant_contact (same email or phone inside this organization; off until listed), account_id, external_id, property_id."},
			{tf: "limits", api: "limits", kind: kJSON, def: "{}", desc: "Per-method link limits as a JSON object (keys: network_handoff, contact_token, account_id, property_id), plus account_id_per_property_id (1 to 20): how many different accounts one anonymous id may be seen with before it is treated as a shared device. Also accounts_per_property_id: the most distinct accounts one anonymous id may be linked to before a further account is a conflict, not a link."},
			{tf: "shared_device_weight", api: "sharedDeviceWeight", kind: kNumber, def: float64(0.5), desc: "How much an anonymous event from a device that carried more than one account counts, 0 to 1 (default 0.5; 1 turns the discount off)."},
			{tf: "cluster_cap", api: "clusterCap", kind: kNumber, desc: "Identifiers one profile may hold before it freezes, 2 to 1000 and at most what the plan allows (50 when unset). A frozen profile takes no new identifiers and no merges until it is reviewed. The organization's rules only: not with property_id."},
			{tf: "property_id", api: "propertyId", kind: kString, replace: true, desc: "The property whose own rules these are. Leave it out for the org's rules. Changing it creates new rules."},
		},
		id: func(v vals) string {
			if p, _ := v["propertyId"].(string); p != "" {
				return p
			}
			return "identity_rules"
		},
		fromID: func(id string) vals {
			if id == "identity_rules" {
				return nil
			}
			return vals{"propertyId": id}
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r struct {
				Rules     vals `json:"rules"`
				Inherited bool `json:"inherited"`
			}
			p, _ := v["propertyId"].(string)
			if err := c.Do(ctx, http.MethodGet, "identity/rules", identityRulesQuery(p), nil, &r); err != nil {
				return nil, err
			}
			if p != "" && r.Inherited { // the override was removed outside Terraform
				return nil, nil
			}
			return r.Rules, nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			p, _ := v["propertyId"].(string)
			if p == "" {
				return nil
			}
			return c.Do(ctx, http.MethodDelete, "identity/rules", identityRulesQuery(p), nil, nil)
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
			p, _ := v["propertyId"].(string)
			if n := v["clusterCap"]; n != nil {
				if p != "" {
					return nil, errors.New("cluster_cap is the organization's: leave it out when property_id is set (a profile spans properties)")
				}
				body["clusterCap"] = n
			}
			return nil, c.Do(ctx, http.MethodPost, "identity/rules", identityRulesQuery(p), body, nil)
		},
	}
}

// identityRulesQuery names the property whose own rules a call is about; empty means the org's.
func identityRulesQuery(propertyID string) url.Values {
	if propertyID == "" {
		return nil
	}
	return url.Values{"propertyId": {propertyID}}
}
