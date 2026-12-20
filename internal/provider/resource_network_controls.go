package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// networkLists are the allow and block lists of a property's network controls (API names).
var networkLists = []struct{ tf, api, desc string }{
	{"shared_branches", "sharedBranches", "Taxonomy branches that may cross; empty means every branch."},
	{"blocked_branches", "blockedBranches", "Taxonomy branches that never cross; a blocked branch beats an allowed one."},
	{"shared_events", "sharedEvents", "Event names that may cross; empty means every event."},
	{"blocked_events", "blockedEvents", "Event names that never cross."},
	{"allowed_sites", "allowedSites", "Other members (org ids or domains) this property works with."},
	{"blocked_sites", "blockedSites", "Other members (org ids or domains) it never works with."},
	{"allowed_niches", "allowedNiches", "Other members by category (taxonomy branches)."},
	{"blocked_niches", "blockedNiches", "Other members by category it never works with."},
}

func newNetworkControlsResource() resource.Resource {
	fields := []field{{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property id."}}
	for _, l := range networkLists {
		fields = append(fields, field{tf: l.tf, api: l.api, kind: kStrings, desc: l.desc})
	}
	fields = append(fields, field{tf: "require_group", api: "requireGroup", kind: kBool, def: false,
		desc: "An event that names no group (groupId) is never shared with the network, so a call site that forgot the group fails closed."})
	fields = append(fields,
		field{tf: "holdout_pct", api: "holdoutPct", kind: kNumber, def: 10.0,
			desc: "The share of people (0 to 50) the property holds out of network interests, so network lift can be measured. 0 turns the experiment off and the lift report is then empty by design."},
		field{tf: "holdout_scope", api: "holdoutScope", kind: kString, def: "returning",
			desc: "Who is held out: returning (people with a history of their own), cold_start (people with none) or all."})
	path := func(v vals) string { return "properties/" + sv(v, "propertyId") + "/network" }
	return &docResource{
		typ:    "network_controls",
		desc:   "What one property shares with the network (NET-4): allow and block lists for taxonomy branches, events and sites, require_group (MK-14) and the lift holdout (holdout_pct, holdout_scope). Every write replaces the controls. Destroy saves empty controls (everything may cross, as the sharing mode allows).",
		fields: fields,
		id:     func(v vals) string { return sv(v, "propertyId") },
		fromID: func(id string) vals { return vals{"propertyId": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r vals
			if err := c.Do(ctx, http.MethodGet, path(v), nil, nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			r["propertyId"] = sv(v, "propertyId")
			return r, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{"requireGroup": v["requireGroup"] == true, "holdoutPct": 10.0, "holdoutScope": "returning"}
			if x, ok := v["holdoutPct"].(float64); ok {
				body["holdoutPct"] = x
			}
			if x, ok := v["holdoutScope"].(string); ok && x != "" {
				body["holdoutScope"] = x
			}
			for _, l := range networkLists {
				if x, ok := v[l.api]; ok {
					body[l.api] = x
				} else {
					body[l.api] = []any{} // the API replaces the document: an unset list is empty
				}
			}
			return nil, c.Do(ctx, http.MethodPut, path(v), nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodPut, path(v), nil, vals{}, nil)
		},
	}
}
