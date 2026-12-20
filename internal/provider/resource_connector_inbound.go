package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// newConnectorInboundResource is the inbound mapping of a signed-envelope source (IN-42): which of the
// sender's types become which events, and what happens to a type no rule takes. The source itself is
// registered with bivrotha_connector_source; this resource only PATCHes its mapping, so destroying it
// puts the source back to no rules and unmapped "drop".
func newConnectorInboundResource() resource.Resource {
	return &docResource{
		typ:  "connector_inbound",
		desc: "The inbound mapping of a signed-envelope source: rules by `<object>.<verb>` type, what to do with a type no rule takes, and whether the sender's person id is trusted. Applies in place; destroying it removes the rules and sets unmapped to drop.",
		fields: []field{
			{tf: "connector", api: "connector", required: true, replace: true, desc: "A signed-envelope integration id from the catalog, or envelope for an organization's own catalog entry."},
			{tf: "source_key", api: "sourceKey", required: true, replace: true, desc: "The source's key (registered with bivrotha_connector_source)."},
			{tf: "inbound", api: "inbound", kind: kJSON, desc: "Rules as JSON (use jsonencode): `<object>.<verb>` to {event, identify?, traits?, interests?, preferences?}, at most 200. A rule that is not listed is removed from the source."},
			{tf: "unmapped", api: "unmapped", def: "drop", desc: "drop counts and ignores a type no rule takes; keep stores it as the event `<object>_<verb>` with attributes.source_type and attributes.unmapped."},
			{tf: "trust_person_id", api: "trustPersonId", kind: kBool, desc: "true: person.id is the shared person key and the account id; false: it is scoped to this source. Left unset, the source keeps its setting."},
			{tf: "reads", api: "reads", kind: kStrings, desc: "Support chat integrations only: [\"panel\"] lets the source read a person's panel with its own secret (GET /v1/connectors/{entry}/panel); an empty list turns the read off. Left unset, the source keeps its setting."},
		},
		id:     func(v vals) string { return sv(v, "connector") + "/" + sv(v, "sourceKey") },
		fromID: func(id string) vals { p := splitID(id, 2); return vals{"connector": p[0], "sourceKey": p[1]} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var rows []vals
			if err := c.Do(ctx, http.MethodGet, "connectors", nil, nil, &rows); err != nil {
				return nil, err
			}
			for _, r := range rows {
				if sv(r, "connector") == sv(v, "connector") && sv(r, "sourceKey") == sv(v, "sourceKey") && r["disabled"] != true {
					return r, nil
				}
			}
			return nil, nil
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			body := vals{"orgId": c.Org, "unmapped": "drop"}
			for _, k := range []string{"inbound", "unmapped", "trustPersonId", "reads"} {
				if x, ok := v[k]; ok {
					body[k] = x
				}
			}
			// the route merges rules, so a rule dropped from the config goes as null
			want, _ := v["inbound"].(map[string]any)
			have, _ := prior["inbound"].(map[string]any)
			inbound := vals{}
			for k, x := range want {
				inbound[k] = x
			}
			for k := range have {
				if _, ok := want[k]; !ok {
					inbound[k] = nil
				}
			}
			body["inbound"] = inbound
			return nil, c.Do(ctx, http.MethodPatch, "connectors/"+url.PathEscape(sv(v, "connector"))+"/"+url.PathEscape(sv(v, "sourceKey")), nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			inbound := vals{}
			if have, ok := v["inbound"].(map[string]any); ok {
				for k := range have {
					inbound[k] = nil
				}
			}
			body := vals{"orgId": c.Org, "inbound": inbound, "unmapped": "drop"}
			return c.Do(ctx, http.MethodPatch, "connectors/"+url.PathEscape(sv(v, "connector"))+"/"+url.PathEscape(sv(v, "sourceKey")), nil, body, nil)
		},
	}
}
