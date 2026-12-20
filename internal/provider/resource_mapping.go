package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Event-field mappings (docs/concepts/taxonomy.md): which taxonomy node a value of an event field means,
// over /api/v1/mappings. One resource is one rule: a field, an optional match and a node.

// matchKey is the canonical text of a rule's match ("" = every value): the JSON object with sorted keys.
func matchKey(m any) string {
	if m == nil {
		return ""
	}
	b, _ := json.Marshal(m)
	return string(b)
}

func newMappingResource() resource.Resource {
	return &docResource{
		typ: "mapping",
		desc: "A rule that maps a value of an event field to a taxonomy node, so events become interests. " +
			"`match` limits the rule to some values (exactly one of `equals`, `oneOf` with up to 200 values, " +
			"`prefix` or `contains`; compared without case, spacing or punctuation); without it the rule applies " +
			"to every value. Rules are tried in the order equals, oneOf, prefix, contains, any: the first match " +
			"wins. A rule with the same match as another of the field replaces it. The API removes the mappings of a " +
			"field together: destroy removes them when this is the field's only rule, and otherwise forgets the rule in " +
			"state and leaves it in effect.",
		fields: []field{
			{tf: "event_name", api: "eventName", required: true, replace: true, desc: "The event the field belongs to."},
			{tf: "source_path", api: "sourcePath", required: true, replace: true, desc: "JSON pointer of the field, e.g. /category."},
			{tf: "taxonomy_node_id", api: "taxonomyNodeId", required: true, desc: "The taxonomy node the matching values mean."},
			{tf: "match", api: "match", kind: kJSON, replace: true, desc: "JSON object (use jsonencode) with exactly one of equals, oneOf (a list, up to 200), prefix or contains. Unset = every value."},
			{tf: "weight", api: "weight", kind: kNumber, def: float64(1), desc: "Weight of the rule, 0 to 1."},
		},
		id: func(v vals) string {
			return sv(v, "eventName") + "|" + sv(v, "sourcePath") + "|" + matchKey(v["match"])
		},
		fromID: func(id string) vals {
			p := strings.SplitN(id, "|", 3)
			for len(p) < 3 {
				p = append(p, "")
			}
			v := vals{"eventName": p[0], "sourcePath": p[1]}
			if p[2] != "" {
				var m any
				if json.Unmarshal([]byte(p[2]), &m) == nil {
					v["match"] = m
				}
			}
			return v
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var rows []vals
			if err := c.Do(ctx, http.MethodGet, "mappings", q("event", sv(v, "eventName")), nil, &rows); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			for _, r := range rows {
				if sv(r, "sourcePath") == sv(v, "sourcePath") && matchKey(r["match"]) == matchKey(v["match"]) {
					return r, nil
				}
			}
			return nil, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{"eventName": v["eventName"], "sourcePath": v["sourcePath"],
				"taxonomyNodeId": v["taxonomyNodeId"], "weight": v["weight"]}
			if v["match"] != nil {
				body["match"] = v["match"]
			}
			var out vals
			if err := c.Do(ctx, http.MethodPut, "mappings", nil, body, &out); err != nil {
				return nil, err
			}
			if out == nil {
				return nil, fmt.Errorf("mapping %s %s: saved but the API returned none", sv(v, "eventName"), sv(v, "sourcePath"))
			}
			return out, nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			var rows []vals
			if err := c.Do(ctx, http.MethodGet, "mappings", q("event", sv(v, "eventName")), nil, &rows); err != nil {
				return err
			}
			for _, r := range rows {
				if sv(r, "sourcePath") == sv(v, "sourcePath") && matchKey(r["match"]) != matchKey(v["match"]) {
					// DELETE /mappings removes every rule of the field, so it is not sent while others remain
					return keptErr("The management API removes the mappings of a field together, and other rules of " +
						sv(v, "sourcePath") + " remain; this rule stays in effect. Destroy the field's other rules too, " +
						"or replace this one with another rule of the same match.")
				}
			}
			return c.Do(ctx, http.MethodDelete, "mappings", q("event", sv(v, "eventName"), "sourcePath", sv(v, "sourcePath")), nil, nil)
		},
	}
}
