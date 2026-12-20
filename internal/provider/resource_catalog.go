package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newCatalogResource() resource.Resource {
	put := func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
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
		// MK-73, MK-76
		body["soldOnPurchase"] = v["soldOnPurchase"]
		if e, ok := v["soldEvents"]; ok {
			body["soldEvents"] = e
		}
		body["retainUnavailableDays"] = v["retainUnavailableDays"]
		body["externalSignalWeight"] = v["externalSignalWeight"]
		body["externalSaveWeight"] = v["externalSaveWeight"]
		if g, ok := v["groupFallback"]; ok {
			body["groupFallback"] = g
		}
		body["replaceMaxDeleteShare"] = v["replaceMaxDeleteShare"]
		// RC-113: both or neither
		body["derivedFrom"] = v["derivedFrom"]
		body["groupBy"] = v["groupBy"]
		out := without(body)
		// removing the derivation from the configuration makes the catalog an ordinary one again (its items stay)
		if v["derivedFrom"] == nil && prior["derivedFrom"] != nil {
			out["derivedFrom"] = nil
			out["groupBy"] = nil
		}
		if err := c.Do(ctx, http.MethodPut, "catalogs", nil, out, nil); err != nil {
			return nil, err
		}
		// RC-63: the stated map is the whole manual map; left out keeps the stored one
		if m, ok := v["complements"]; ok {
			return nil, c.Do(ctx, http.MethodPut, "catalogs/complements", nil, vals{"catalog": v["name"], "map": m, "mode": "replace"}, nil)
		}
		return nil, nil
	}
	return &docResource{
		typ:  "catalog",
		desc: "A named recommendation catalog (REC-4). Destroy deletes it with its items and feeds.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Catalog name (^[a-z0-9][a-z0-9_-]{0,63}$)."},
			{tf: "description", api: "description", def: "", desc: "What the catalog holds."},
			{tf: "vector", api: "vector", kind: kJSON, desc: "Item vector space (MK-40) as JSON (use jsonencode): {name, dimensions (8-1024), metric (cosine, dot or l2)}. Changing it while items hold vectors is refused (409); clear them first with DELETE /catalogs/vectors. Removing this attribute from the configuration clears the declaration and every item vector (the items stay)."},
			{tf: "vectors", api: "vectors", kind: kJSON, desc: "Up to 4 named vector spaces (RC-62) as JSON (use jsonencode): {name = {dim = 8-1024, source = \"client\" | \"computed\" | \"endpoint\", metric = cosine, dot or l2 (client only), url, secretRef, input}}. A client space takes the vectors items send as `vectors.<name>`, a computed space is filled by Bivrotha from the item's words, an endpoint space is fetched from your https embedding endpoint. Not together with `vector`. Changing or removing a space that holds vectors is refused (409 vector_space_locked); empty it first with PUT /catalogs?resetVectors=<name>."},
			{tf: "sell_score", api: "sellScore", kind: kJSON, desc: "Sell-through score (MK-38) as JSON {enabled, horizonDays} (horizonDays 7-90, default 30; use jsonencode). Off by default; the model trains weekly once the catalog has 500 listed items with sales. Leave it out to keep the current setting."},
			{tf: "sold_retention_days", api: "soldRetentionDays", kind: kNumber, def: float64(90), desc: "Days a sold or ended item stays as a tombstone (readable, usable as an anchor, never recommended) before the catalog job deletes it, 1-365 (RC-21)."},
			{tf: "stock_from_events", api: "stockFromEvents", kind: kBool, def: false, desc: "When true, a server-authenticated purchase, order_completed or inventory_sold event lowers the stock of the items it names and an item at stock 0 becomes sold (RC-23). Restock with PATCH /catalogs/items."},
			{tf: "sold_on_purchase", api: "soldOnPurchase", kind: kBool, def: false, desc: "MK-73: when true, a live event named in sold_events, sent with server credentials and effects all (never a browser's, an import's, a test or a duplicate), lowers the stock of the items it names when it is accepted; an item at stock 0 (none set counts as one unit) becomes sold and leaves every recommend answer from the next call."},
			{tf: "sold_events", api: "soldEvents", kind: kStrings, desc: "MK-73: the event names that count as a sale for sold_on_purchase (1-20). Unset = purchase."},
			{tf: "retain_unavailable_days", api: "retainUnavailableDays", kind: kNumber, def: float64(90), desc: "MK-73: days a row a replace, replace feed run or warehouse delete would delete stays as an unavailable item (never recommended, still an anchor of similar) before the catalog job deletes it (0-365; 0 deletes at once)."},
			{tf: "external_signal_weight", api: "externalSignalWeight", kind: kNumber, def: float64(0.25), desc: "MK-76: how much views and saves reported by another system (PUT /catalogs/items/signals) count in popular and trending (0-5; 0 leaves ranking as if none were reported)."},
			{tf: "external_save_weight", api: "externalSaveWeight", kind: kNumber, def: float64(3), desc: "MK-76: how many views one reported save is worth in popular (0-100)."},
			{tf: "pair_level", api: "pairLevel", def: "auto", desc: "Which level viewed_together, bought_together, for_you, popular_in_segment and lookalike count at (MK-39): auto (what people did with the item and, where it has none, with the items of its product group: the groupId of the catalog item, else the same brand and category), item (the item only) or group (the product group first)."},
			{tf: "group_fallback", api: "groupFallback", kind: kJSON, desc: "The key an item without a productKey takes in this catalog (MK-39), as JSON (use jsonencode): {fields, priceBands}. fields are 1-6 of brand, category, owner, attributes.<key>; priceBands are ascending upper bounds (up to 20) that add the price band to the key, or null for none. An item whose fields are all empty has no fallback key. Unset: the brand, the top of the category path and the best taxonomy node. Changing it recomputes the keys of the catalog's items."},
			{tf: "derived_from", api: "derivedFrom", desc: "RC-113: the name of a catalog this one is derived from: its items are one per group of the source's items (set group_by too), rebuilt by the catalog job within 15 minutes of a change, and the recommend strategies work on them (sellers to follow, brands to explore). The source must exist and not be derived itself. Changing it empties the catalog and rebuilds it; removing it makes the catalog ordinary again and keeps its items. A derived catalog refuses feeds, imports and replace (409 derived_catalog)."},
			{tf: "group_by", api: "groupBy", desc: "RC-113: the field of the source's items whose value is a group, one derived item each: owner, brand, category or attributes.<key>. Set together with derived_from."},
			{tf: "complements", api: "complements", kind: kMapStrings, desc: "RC-63: the categories that complete a look, as the manual map of PUT /catalogs/complements: a category path prefix to the 1-20 category path prefixes that go with it, best first (up to 500 keys; strings up to 512 characters). Matched without regard to case on whole ` > ` segments; the longest key wins. The recommend strategy `complements` ranks the items of those categories for an anchor item. Replaces the whole manual map of the catalog; leave it out to keep the stored one. Pairs learned from purchases are not part of it."},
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
			// RC-63: the manual map is read from its own route (the learned pairs are not config)
			if err == nil && row != nil {
				var got struct {
					Map map[string]any `json:"map"`
				}
				if _, ok := v["complements"]; ok {
					if e := c.Do(ctx, http.MethodGet, "catalogs/complements", q("catalog", sv(v, "name")), nil, &got); e != nil {
						return nil, e
					}
					row["complements"] = got.Map
				}
			}
			return row, err
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			if _, err := put(ctx, c, v, prior); err != nil {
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
