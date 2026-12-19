package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newIdentityKindResource() resource.Resource {
	return &docResource{
		typ:  "identity_kind",
		desc: "One of your own identifier kinds (MK-56), such as member_id. Events carry it in subject.identifiers; it applies to later events only. Deleting it is refused while ids of the kind are stored.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Lower-case kind name, 32 characters at most. Built-in kind names are reserved."},
			{tf: "label", api: "label", def: "", desc: "Free text for the dashboard."},
			{tf: "may_merge", api: "mayMerge", kind: kBool, def: false, desc: "Two profiles holding the same id may merge (the identity rules must list external_id)."},
			{tf: "verified_only", api: "verifiedOnly", kind: kBool, def: true, desc: "Only a value sent with verified: true may merge profiles."},
			{tf: "limit_per_profile", api: "limitPerProfile", kind: kNumber, desc: "Most ids of this kind on one profile; unset for no limit."},
			{tf: "normalize", api: "normalize", def: "exact", desc: "How the value is written before it becomes a key: exact, lower or digits."},
		},
		id:     func(v vals) string { return sv(v, "name") },
		fromID: func(id string) vals { return vals{"name": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r struct {
				Kinds []map[string]any `json:"kinds"`
			}
			if err := c.Do(ctx, http.MethodGet, "identity/kinds", nil, nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			for _, row := range r.Kinds {
				if sv(row, "name") == sv(v, "name") {
					return row, nil
				}
			}
			return nil, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			return nil, c.Do(ctx, http.MethodPut, "identity/kinds", nil, without(v), nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "identity/kinds", q("name", sv(v, "name")), nil, nil)
		},
	}
}
