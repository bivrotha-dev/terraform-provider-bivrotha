package provider

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// newComputedTraitSetResource installs one of the shipped sets of computed traits (MK-92).
// Destroying it removes nothing: the traits stay (delete them with bivrotha_computed_trait).
func newComputedTraitSetResource() resource.Resource {
	return &docResource{
		typ:  "computed_trait_set",
		desc: "An installable set of computed traits (MK-92): listing_priors or conversation_signals. Applying installs the set (POST /computed-traits/sets/{name}) so every profile returns its traits under `computed`; with merge (the default) a trait the org already has keeps its definition. Destroying the resource removes nothing.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Set name: listing_priors or conversation_signals."},
			{tf: "version", api: "version", kind: kNumber, desc: "The set version; default the newest."},
			{tf: "merge", api: "merge", kind: kBool, def: true, writeOnly: true, desc: "Keep traits the org already has as they are (default true); false writes every trait as the set defines it."},
		},
		id:     func(v vals) string { return sv(v, "name") },
		fromID: func(id string) vals { return vals{"name": id} },
		// installed means the org has every trait of the set; the row reads back as the installed version
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			row, err := c.findIn(ctx, "computed-traits/sets", nil, "name", sv(v, "name"))
			if err != nil || row == nil || row["installedVersion"] == nil {
				return nil, err
			}
			traits, _ := row["traits"].([]any)
			if n, _ := row["installedTraits"].(float64); int(n) != len(traits) {
				return nil, nil
			}
			return vals{"name": row["name"], "version": row["installedVersion"]}, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			query := url.Values{}
			if n, ok := v["version"].(float64); ok {
				query.Set("version", strconv.Itoa(int(n)))
			}
			if m, ok := v["merge"].(bool); !ok || m {
				query.Set("merge", "true")
			}
			return nil, c.Do(ctx, http.MethodPost, "computed-traits/sets/"+url.PathEscape(sv(v, "name")), query, nil, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return keptErr("the traits of the set stay: delete them with bivrotha_computed_trait")
		},
	}
}
