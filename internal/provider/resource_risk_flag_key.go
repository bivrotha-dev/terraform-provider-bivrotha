package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newRiskFlagKeyResource() resource.Resource {
	return &docResource{
		typ:  "risk_flag_key",
		desc: "A risk flag key (MK-102): whether its observed entries are hidden from audiences, journeys and predictions until a risk_flag_corroborated event confirms one. A key the organization never lists is inert. Deleting it makes the key inert again; entries already on profiles stay.",
		fields: []field{
			{tf: "key", api: "key", required: true, replace: true, desc: "Lower-case letters, digits and _, starting with a letter; 64 characters at most."},
			{tf: "inert", api: "inert", kind: kBool, def: true, desc: "true: observed entries are kept on the profile but not read by audiences until corroborated. false: the first signal counts."},
			{tf: "description", api: "description", def: "", desc: "What the key means, up to 500 characters."},
		},
		id:     func(v vals) string { return sv(v, "key") },
		fromID: func(id string) vals { return vals{"key": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r struct {
				Keys []map[string]any `json:"keys"`
			}
			if err := c.Do(ctx, http.MethodGet, "profiles/flag-keys", nil, nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			for _, row := range r.Keys {
				if sv(row, "key") == sv(v, "key") {
					return row, nil
				}
			}
			return nil, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			return nil, c.Do(ctx, http.MethodPut, "profiles/flag-keys", nil, without(v), nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "profiles/flag-keys", q("key", sv(v, "key")), nil, nil)
		},
	}
}
