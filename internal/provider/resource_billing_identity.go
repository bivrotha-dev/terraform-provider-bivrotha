package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// billingIdentityRow reads the org's link to its payer; the caps are the whole map, so a cap added
// outside Terraform shows as drift. An org that pays for itself has no link (nil).
func billingIdentityRow(ctx context.Context, c *Client, _ vals) (vals, error) {
	var out struct {
		Identity vals `json:"identity"`
	}
	if err := c.Do(ctx, http.MethodGet, "billing/identity", nil, nil, &out); err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if out.Identity == nil {
		return nil, nil
	}
	if out.Identity["quotaCaps"] == nil {
		out.Identity["quotaCaps"] = map[string]any{}
	}
	return out.Identity, nil
}

// billingIdentityBody is the PUT body. quotaCaps is always sent, so removing the argument removes the
// caps; autoConnect is off, because a source made as a side effect would not be in the configuration.
func billingIdentityBody(v vals) vals {
	caps := v["quotaCaps"]
	if caps == nil {
		caps = map[string]any{}
	}
	body := vals{"billingOrgId": v["billingOrgId"], "quotaCaps": caps, "autoConnect": false}
	for _, k := range []string{"platform", "externalRef"} {
		if v[k] != nil {
			body[k] = v[k]
		}
	}
	return body
}

func newBillingIdentityResource() resource.Resource {
	return &docResource{
		typ: "billing_identity",
		desc: "Links this org to the org that pays for it (OP-101): the two form an org group, the payer is the parent and " +
			"this org its child. The child uses the payer's plan and its use is pooled into the payer's quotas and invoice. " +
			"quota_caps is a JSON map of meter to the most this org may use in a month inside the pool, " +
			"jsonencode({accepted_events = 1000}): past it this org alone answers 429 quota_exceeded with scope org_sub_limit. " +
			"There is one per org; destroy unlinks it (it pays for itself again). 409 billing_link_chain, billing_link_self " +
			"or billing_link_has_dependents when the link is not allowed. Needs billing.manage here and org.manage on the payer.",
		fields: []field{
			{tf: "billing_org_id", api: "billingOrgId", required: true, desc: "The org that pays for this one."},
			{tf: "platform", api: "platform", desc: "Slug of the linked platform whose account this is."},
			{tf: "external_ref", api: "externalRef", desc: "The billing account's id on that platform."},
			{tf: "quota_caps", api: "quotaCaps", kind: kJSON, desc: "JSON map (jsonencode) of meter to this org's own monthly cap inside the group's pool. Unset is no caps."},
		},
		id:     func(vals) string { return "billing_identity" },
		fromID: func(string) vals { return vals{} },
		read:   billingIdentityRow,
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			if err := c.Do(ctx, http.MethodPut, "billing/identity", nil, billingIdentityBody(v), nil); err != nil {
				return nil, err
			}
			return billingIdentityRow(ctx, c, v)
		},
		del: func(ctx context.Context, c *Client, _ vals) error {
			err := c.Do(ctx, http.MethodDelete, "billing/identity", nil, nil, nil)
			if isNotFound(err) {
				return nil
			}
			return err
		},
	}
}
