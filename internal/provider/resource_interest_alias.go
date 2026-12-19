package provider

import (
	"context"
	"fmt"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Interest aliases (docs/guides/profiles.md): spellings of one interest value folded onto a canonical value,
// over /api/v1/interests/aliases. One resource is one canonical value of one kind with its spellings.

func strList(x any) []any {
	l, _ := x.([]any)
	return l
}

func newInterestAliasResource() resource.Resource {
	return &docResource{
		typ: "interest_alias",
		desc: "Spellings of one interest value folded onto a canonical value for a kind (brand, category, size or " +
			"an item attribute name), so \"Nike SB\" and \"NIKE inc.\" build one private/brand/nike interest. Write " +
			"values in their normalised form (lower-case, no punctuation, single spaces): the API normalises them " +
			"and a different spelling in the configuration shows as a change. Aliases do not chain; a value cannot " +
			"be both a canonical value and an alias (422 alias_cycle). Up to 20,000 aliases per org. New events use " +
			"an alias at once; profiles stored earlier follow after POST /interests/aliases/apply (CLI: " +
			"`bivrotha interests aliases apply`).",
		fields: []field{
			{tf: "kind", api: "kind", required: true, replace: true, desc: "brand, category, size or an item attribute name."},
			{tf: "canonical", api: "to", required: true, replace: true, desc: "The canonical value every spelling folds onto."},
			{tf: "aliases", api: "from", kind: kStrings, required: true, desc: "The spellings that fold onto the canonical value (1 to 200)."},
		},
		id:     func(v vals) string { return sv(v, "kind") + "/" + sv(v, "to") },
		fromID: func(id string) vals { p := splitID(id, 2); return vals{"kind": p[0], "to": p[1]} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "interests/aliases",
				q("kind", sv(v, "kind"), "search", sv(v, "to"), "limit", "100"), "to", sv(v, "to"))
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			from := strList(v["from"])
			if len(from) == 0 {
				return nil, fmt.Errorf("interest_alias %s: aliases needs at least one spelling", sv(v, "to"))
			}
			// spellings dropped from the configuration stop folding
			keep := map[string]bool{}
			for _, f := range from {
				keep[fmt.Sprint(f)] = true
			}
			for _, old := range strList(prior["from"]) {
				if !keep[fmt.Sprint(old)] {
					if err := c.Do(ctx, http.MethodDelete, "interests/aliases",
						q("kind", sv(v, "kind"), "from", fmt.Sprint(old)), nil, nil); err != nil && !isNotFound(err) {
						return nil, err
					}
				}
			}
			var out vals
			err := c.Do(ctx, http.MethodPut, "interests/aliases", nil,
				vals{"kind": v["kind"], "from": from, "to": v["to"]}, &out)
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			for _, f := range strList(v["from"]) {
				if err := c.Do(ctx, http.MethodDelete, "interests/aliases",
					q("kind", sv(v, "kind"), "from", fmt.Sprint(f)), nil, nil); err != nil && !isNotFound(err) {
					return err
				}
			}
			return nil
		},
	}
}
