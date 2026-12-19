package provider

import (
	"context"
	"net/http"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// consentGroupMembers keeps a group's members upper-case, without repeats and sorted, the form the
// API lists them in, so state compares stably.
func consentGroupMembers(members []any) []any {
	seen := map[string]bool{}
	out := []any{}
	for _, m := range members {
		s, ok := m.(string)
		if !ok {
			continue
		}
		s = strings.ToUpper(strings.TrimSpace(s))
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].(string) < out[j].(string) })
	return out
}

func newConsentRegionGroupResource() resource.Resource {
	return &docResource{
		typ:  "consent_region_group",
		desc: "One of the org's own consent region groups (CS-8): a name a region policy row (bivrotha_consent_settings) may use as its region, for countries (DE), subdivisions (CA-QC) and built-in groups (EEA, UK) that share a policy. The built-in groups EU, EEA, UK and US_OPT_OUT_STATES cannot be managed. Destroy is refused (409 group_in_use) while a policy row names the group. Sensitive under an approval policy: prefer `bivrotha apply`, or set the provider's approval_id.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Group name: 4 to 32 characters (A-Z, 0-9, _), starting with a letter."},
			{tf: "members", api: "members", kind: kStrings, required: true, desc: "Countries (DE), subdivisions (CA-QC) and built-in group names (EEA, UK). Groups do not nest."},
			{tf: "description", api: "description", def: "", desc: "Free text, up to 200 characters."},
		},
		id:     func(v vals) string { return strings.ToUpper(sv(v, "name")) },
		fromID: func(id string) vals { return vals{"name": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r struct {
				Custom []struct {
					Name        string `json:"name"`
					Members     []any  `json:"members"`
					Description string `json:"description"`
				} `json:"custom"`
			}
			if err := c.Do(ctx, http.MethodGet, "consent/region-groups", q("orgId", c.Org), nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			want := strings.ToUpper(sv(v, "name"))
			for _, g := range r.Custom {
				if g.Name == want {
					return vals{"name": g.Name, "members": consentGroupMembers(g.Members), "description": g.Description}, nil
				}
			}
			return nil, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			members, _ := v["members"].([]any)
			body := vals{"orgId": c.Org, "members": consentGroupMembers(members)}
			if d := sv(v, "description"); d != "" {
				body["description"] = d
			}
			return nil, c.Do(ctx, http.MethodPut, "consent/region-groups/"+strings.ToUpper(sv(v, "name")), nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "consent/region-groups/"+strings.ToUpper(sv(v, "name")), q("orgId", c.Org), nil, nil)
		},
	}
}
