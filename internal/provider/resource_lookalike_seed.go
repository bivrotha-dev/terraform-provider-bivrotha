package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Lookalikes (docs/lookalikes.md): the org's seeds, over /api/v1/lookalike/seeds.

func newLookalikeSeedResource() resource.Resource {
	return &docResource{
		typ: "lookalike_seed",
		desc: "A lookalike seed: the people new visitors are compared with, from a segment, audience, uploaded list or " +
			"predicate (at least 50 members). Use it in audiences as lookalike(\"<name>\", 90). Any change recreates it.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Seed name."},
			{tf: "source", api: "source", required: true, replace: true, desc: "segment, audience, list or predicate."},
			{tf: "ref", api: "ref", required: true, replace: true, desc: "Segment, audience or list id, or the predicate."},
			{tf: "unit", api: "unit", replace: true, def: "person", desc: "person (default) or group: a seed of groups from an audience of groups, finding similar groups."},
			{tf: "group_kind", api: "groupKind", replace: true, desc: "Kind of group; required when unit is group."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "lookalike/seeds", nil, "id", sv(v, "$id"))
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			switch v["source"] {
			case "segment", "audience", "list", "predicate":
			default:
				return nil, fmt.Errorf("source must be segment, audience, list or predicate, got %v", v["source"])
			}
			var out vals
			body := vals{"name": v["name"], "source": v["source"], "ref": v["ref"]}
			if u := sv(v, "unit"); u != "" {
				body["unit"] = u
			}
			if k := sv(v, "groupKind"); k != "" {
				body["groupKind"] = k
			}
			err := c.Do(ctx, http.MethodPost, "lookalike/seeds", nil, body, &out)
			if err == nil && (out == nil || out["id"] == nil) {
				err = fmt.Errorf("lookalike seed created but the API returned no id")
			}
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "lookalike/seeds/"+url.PathEscape(sv(v, "$id")), nil, nil, nil)
		},
	}
}
