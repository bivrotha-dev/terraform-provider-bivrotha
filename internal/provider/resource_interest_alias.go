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

// findAliasGroup pages through the groups matching the canonical value until the one whose `to` it is turns
// up; a search term that also matches many other groups cannot push it off the first page.
func findAliasGroup(ctx context.Context, c *Client, kind, to string) (vals, error) {
	cursor := ""
	for {
		query := q("kind", kind, "search", to, "limit", "100")
		if cursor != "" {
			query.Set("cursor", cursor)
		}
		var page struct {
			Items      []vals  `json:"items"`
			NextCursor *string `json:"nextCursor"`
		}
		if err := c.Do(ctx, http.MethodGet, "interests/aliases", query, nil, &page); err != nil {
			if isNotFound(err) {
				return nil, nil
			}
			return nil, err
		}
		for _, g := range page.Items {
			if fmt.Sprint(g["to"]) == to {
				return g, nil
			}
		}
		if page.NextCursor == nil || *page.NextCursor == "" {
			return nil, nil
		}
		cursor = *page.NextCursor
	}
}

func newInterestAliasResource() resource.Resource {
	return &docResource{
		typ: "interest_alias",
		desc: "Spellings of one interest value folded onto a canonical value for a kind (brand, category, size or " +
			"an item attribute name), so \"Nike SB\" and \"NIKE inc.\" build one private/brand/nike interest. Write " +
			"values in their normalised form (lower-case, no punctuation, single spaces): the API normalises them " +
			"and a different spelling in the configuration shows as a change. Aliases do not chain: a spelling that is " +
			"already a canonical value is re-pointed with its aliases, and a canonical value that is itself an alias " +
			"stands for what it points at (422 alias_cycle only when a value would point at itself). Up to 20,000 aliases per org. New events use " +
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
			return findAliasGroup(ctx, c, sv(v, "kind"), sv(v, "to"))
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
