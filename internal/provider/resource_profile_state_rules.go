package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Intent and lifecycle rules (PF-4, docs/concepts/profile-state.md): the org's, or one property's,
// over /api/v1/profiles/state-rules. The API stores the rules a scope sets and fills the rest with
// defaults on read; `stored` is what this resource compares.

func newProfileStateRulesResource() resource.Resource {
	scope := func(v vals) string {
		if p := sv(v, "propertyId"); p != "" {
			return p
		}
		return "org"
	}
	put := func(ctx context.Context, c *Client, v vals) error {
		body := vals{"orgId": c.Org, "lifecycle": orMap(v["lifecycle"]), "intent": orMap(v["intent"])}
		if p := sv(v, "propertyId"); p != "" {
			body["property"] = p
		}
		return c.Do(ctx, http.MethodPut, "profiles/state-rules", nil, body, nil)
	}
	return &docResource{
		typ: "profile_state_rules",
		desc: "The rules behind a profile's intent (browse, research, compare, purchase_ready) and lifecycle " +
			"(new, returning, engaged, lapsing): the window, the events that mean purchase-ready, compare or " +
			"research, the idle limit and the session thresholds. Without property_id they are the org's; a " +
			"property's rules replace the org's wholesale. Every attribute you leave out takes the default, and " +
			"each apply replaces the scope's rules. Destroy drops them, so the next level up applies again.",
		fields: []field{
			{tf: "property_id", api: "propertyId", replace: true, desc: "A property of the org; unset for the org's own rules."},
			// not `lifecycle`: Terraform reserves that root name for the meta-argument
			{tf: "lifecycle_rules", api: "lifecycle", kind: kJSON, desc: "JSON object (use jsonencode): lapsingAfterDays, newMaxSessions, engagedMinSessions, engagedWithinDays, sessionEvents, activityEvents. Give only the fields you change."},
			{tf: "intent", api: "intent", kind: kJSON, desc: "JSON object (use jsonencode): windowDays, purchaseReadyEvents, compareEvents, researchEvents, viewEvents, researchMinViews. Give only the fields you change."},
			{tf: "updated_at", api: "updatedAt", computed: true, desc: "When the rules last changed."},
		},
		id: scope,
		fromID: func(id string) vals {
			if id == "org" {
				return vals{}
			}
			return vals{"propertyId": id}
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r struct {
				Source    string         `json:"source"`
				Stored    map[string]any `json:"stored"`
				UpdatedAt string         `json:"updatedAt"`
			}
			query := q()
			want := "org"
			if p := sv(v, "propertyId"); p != "" {
				query, want = q("property", p), "property"
			}
			if err := c.Do(ctx, http.MethodGet, "profiles/state-rules", query, nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			// Another level's rules apply: this scope has none of its own, so it is gone.
			if r.Source != want {
				return nil, nil
			}
			out := vals{"lifecycle": orMap(r.Stored["lifecycle"]), "intent": orMap(r.Stored["intent"]), "updatedAt": r.UpdatedAt}
			if p := sv(v, "propertyId"); p != "" {
				out["propertyId"] = p
			}
			return out, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			return nil, put(ctx, c, v)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			query := q()
			if p := sv(v, "propertyId"); p != "" {
				query = q("property", p)
			}
			return c.Do(ctx, http.MethodDelete, "profiles/state-rules", query, nil, nil)
		},
	}
}

// orMap is a JSON object as a map, or an empty one (the API takes {} for "all defaults").
func orMap(x any) map[string]any {
	if m, ok := x.(map[string]any); ok {
		return m
	}
	return map[string]any{}
}
