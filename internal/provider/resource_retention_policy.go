package provider

import (
	"context"
	"net/http"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newRetentionPolicyResource() resource.Resource {
	return &docResource{
		typ:  "retention_policy",
		desc: "An event retention policy (CON-8, CS-54): events matching the scope are deleted once older than `days`. The shortest matching policy wins, and a policy can only shorten the event window (GET /retention `maxDays`). Set at least one of event_name, purpose, property_id and region; an unset one means any.",
		fields: []field{
			{tf: "event_name", api: "eventName", replace: true, desc: "Event the policy covers; unset = any."},
			{tf: "purpose", api: "purpose", replace: true, desc: "Purpose (analytics, advertising, personalization, recommendations, measurement, research, security, clean_room); unset = any."},
			{tf: "property_id", api: "propertyId", replace: true, desc: "Property id; unset = any."},
			{tf: "region", api: "region", replace: true, desc: "Visitor region: a group (EU, EEA, UK), a country (DE) or a subdivision (CA-QC); unset = any."},
			{tf: "days", api: "days", kind: kNumber, required: true, desc: "Days to keep matching events (1 or more)."},
		},
		id: func(v vals) string {
			return strings.Join([]string{star(v, "eventName"), star(v, "purpose"), star(v, "propertyId"), star(v, "region")}, "/")
		},
		fromID: func(id string) vals {
			p := splitID(id, 4)
			v := vals{}
			for i, k := range []string{"eventName", "purpose", "propertyId", "region"} {
				if p[i] != "" && p[i] != "*" {
					v[k] = p[i]
				}
			}
			return v
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) { return retentionFind(ctx, c, v) },
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			policy := vals{"days": v["days"]}
			for _, k := range []string{"eventName", "purpose", "propertyId", "region"} {
				policy[k] = v[k]
			}
			return nil, c.Do(ctx, http.MethodPut, "retention", nil, vals{"orgId": c.Org, "policy": policy}, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			row, err := retentionFind(ctx, c, v)
			if row == nil || err != nil {
				return err
			}
			return c.Do(ctx, http.MethodDelete, "retention", q("id", sv(row, "id")), nil, nil)
		},
	}
}

// star is a scope part of the resource id: "*" when the policy leaves it open.
func star(v vals, k string) string {
	if s := sv(v, k); s != "" {
		return s
	}
	return "*"
}

// retentionFind returns the live policy with the scope of v, or nil.
func retentionFind(ctx context.Context, c *Client, v vals) (vals, error) {
	var r struct {
		Policies []vals `json:"policies"`
	}
	if err := c.Do(ctx, http.MethodGet, "retention", nil, nil, &r); err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	for _, p := range r.Policies {
		same := true
		for _, k := range []string{"eventName", "purpose", "propertyId", "region"} {
			same = same && strings.EqualFold(sv(p, k), sv(v, k))
		}
		if same {
			return p, nil
		}
	}
	return nil, nil
}
