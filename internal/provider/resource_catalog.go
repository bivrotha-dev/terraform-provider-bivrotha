package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newCatalogResource() resource.Resource {
	put := func(ctx context.Context, c *Client, v vals) (vals, error) {
		body := vals{"name": v["name"], "description": sv(v, "description"), "vector": v["vector"]}
		if vs, ok := v["vectors"]; ok {
			body["vectors"] = vs
		}
		if s, ok := v["sellScore"]; ok {
			body["sellScore"] = s
		}
		body["soldRetentionDays"] = v["soldRetentionDays"]
		body["stockFromEvents"] = v["stockFromEvents"]
		body["pairLevel"] = v["pairLevel"]
		body["replaceMaxDeleteShare"] = v["replaceMaxDeleteShare"]
		return nil, c.Do(ctx, http.MethodPut, "catalogs", nil, without(body), nil)
	}
	return &docResource{
		typ:  "catalog",
		desc: "A named recommendation catalog (REC-4). Destroy deletes it with its items and feeds.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Catalog name (^[a-z0-9][a-z0-9_-]{0,63}$)."},
			{tf: "description", api: "description", def: "", desc: "What the catalog holds."},
			{tf: "vector", api: "vector", kind: kJSON, desc: "Item vector space (MK-40) as JSON (use jsonencode): {name, dimensions (8-1024), metric (cosine, dot or l2)}. Changing it while items hold vectors is refused (409); clear them first with DELETE /catalogs/vectors. Removing this attribute from the configuration clears the declaration and every item vector (the items stay)."},
			{tf: "vectors", api: "vectors", kind: kJSON, desc: "Up to 4 named vector spaces (RC-62) as JSON (use jsonencode): {name = {dim = 8-1024, source = \"client\" | \"computed\" | \"endpoint\", metric = cosine, dot or l2 (client only), url, secret_ref, input}}. A client space takes the vectors items send as `vectors.<name>`, a computed space is filled by Bivrotha from the item's words, an endpoint space is fetched from your https embedding endpoint. Not together with `vector`. Changing or removing a space that holds vectors is refused (409 vector_space_locked); empty it first with PUT /catalogs?resetVectors=<name>."},
			{tf: "sell_score", api: "sellScore", kind: kJSON, desc: "Sell-through score (MK-38) as JSON {enabled, horizonDays} (horizonDays 7-90, default 30; use jsonencode). Off by default; the model trains weekly once the catalog has 500 listed items with sales. Leave it out to keep the current setting."},
			{tf: "sold_retention_days", api: "soldRetentionDays", kind: kNumber, def: float64(90), desc: "Days a sold or ended item stays as a tombstone (readable, usable as an anchor, never recommended) before the catalog job deletes it, 1-365 (RC-21)."},
			{tf: "stock_from_events", api: "stockFromEvents", kind: kBool, def: false, desc: "When true, a server-authenticated purchase, order_completed or inventory_sold event lowers the stock of the items it names and an item at stock 0 becomes sold (RC-23). Restock with PATCH /catalogs/items."},
			{tf: "pair_level", api: "pairLevel", def: "auto", desc: "Which level viewed_together, bought_together, for_you, popular_in_segment and lookalike count at (MK-39): auto (what people did with the item and, where it has none, with the items of its product group: the groupId of the catalog item, else the same brand and category), item (the item only) or group (the product group first)."},
			{tf: "replace_max_delete_share", api: "replaceMaxDeleteShare", kind: kNumber, def: float64(0.5), desc: "The share (0-1) of a catalog of 20 items or more that a replace (session commit, single-request replace or feed run) may delete without force; a bigger one is refused with 409 replace_would_delete_too_much (RC-38)."},
		},
		id:     func(v vals) string { return sv(v, "name") },
		fromID: func(id string) vals { return vals{"name": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			row, err := c.findIn(ctx, "catalogs", nil, "name", sv(v, "name"))
			// coverage is a count the API adds to the declaration: it is not config
			if vec, ok := row["vector"].(map[string]any); ok {
				delete(vec, "coverage")
			}
			// RC-62: the item count, the model and the last endpoint run are results; a default metric or
			// input the configuration did not state is not drift
			if spaces, ok := row["vectors"].(map[string]any); ok {
				want, _ := v["vectors"].(map[string]any)
				for name, sp := range spaces {
					m, ok := sp.(map[string]any)
					if !ok {
						continue
					}
					for _, k := range []string{"count", "model", "lastError", "lastRunAt"} {
						delete(m, k)
					}
					given, _ := want[name].(map[string]any)
					if _, set := given["metric"]; !set && m["metric"] == "cosine" {
						delete(m, "metric")
					}
					if _, set := given["input"]; !set {
						delete(m, "input")
					}
				}
			}
			// the live setting also carries status, auc and examples: they are results, not configuration
			if m, ok := row["sellScore"].(map[string]any); ok && err == nil {
				row["sellScore"] = map[string]any{"enabled": m["enabled"], "horizonDays": m["horizonDays"]}
			}
			return row, err
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			if _, err := put(ctx, c, v); err != nil {
				return nil, err
			}
			// PUT without vector keeps the declaration: removing it from config clears it (items stay)
			if v["vector"] == nil && prior["vector"] != nil {
				return nil, c.Do(ctx, http.MethodDelete, "catalogs/vectors", q("name", sv(v, "name")), nil, nil)
			}
			return nil, nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "catalogs", q("name", sv(v, "name")), nil, nil)
		},
	}
}
