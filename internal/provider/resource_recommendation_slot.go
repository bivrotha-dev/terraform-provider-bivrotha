package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newRecommendationSlotResource() resource.Resource {
	put := func(ctx context.Context, c *Client, v vals) (vals, error) {
		return nil, c.Do(ctx, http.MethodPut, "catalogs/slots", nil, without(v), nil)
	}
	return &docResource{
		typ:  "recommendation_slot",
		desc: "A named recommendation slot (REC-4): catalog, strategy, filters, rules and an optional experiment flag.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Slot name."},
			{tf: "catalog", api: "catalog", required: true, desc: "Catalog name."},
			{tf: "strategy", api: "strategy", def: "for_you", desc: "Default strategy."},
			{tf: "filters", api: "filters", kind: kJSON, def: "{}", desc: "Filters as JSON (use jsonencode)."},
			{tf: "rules", api: "rules", kind: kJSON, def: "{}", desc: "Merchandising rules as JSON: pin, boost, bury, diversity (one {field, max, minGap} or a list of up to 5), explore {share 0..0.5}, fatigue, affinity, statedPreference, networkInterests. A boost or bury entry takes one matcher: value, values (any of up to 100), range (gte, gt, lte, lt) or decay (a half-life such as 14d on createdAt, updatedAt or restockedAt); op eq (default), lt, lte, gt or gte with value compares numerically on sell_score, price, stock, riskScore, ownerRating, attributes.<key> or owner.<key>. affinity (price, condition; 0 to 1) lifts the price band and condition the person tends to pick, statedPreference (weight 0 to 5, perField) the stated brand and size, and networkInterests = false keeps the network out of the ranking, e.g. jsonencode({boost = [{field = \"priceVsReference\", range = {lte = 0.8}, weight = 0.5}], networkInterests = false})."},
			{tf: "preferences", api: "preferences", kind: kJSON, def: "{}", desc: "Rules for stated preference keys as JSON (use jsonencode): {brand = {mode = \"lift\", weight = 1}, condition = {mode = \"filter\"}}. Modes off, lift (weight 0-5, default 0.5) and filter; a request's own preferences win per key."},
			{tf: "limit", api: "limit", kind: kNumber, def: float64(10), desc: "Items returned, 1-100."},
			{tf: "flag_key", api: "flagKey", desc: "Flag whose variants configure the slot (see variants)."},
			{tf: "timeout_ms", api: "timeoutMs", kind: kNumber, desc: "Default deadline in milliseconds, 20-5000: past it the call answers with the non-personal fallback. A request's own timeoutMs wins. Unset = no slot deadline; it is cleared on apply when removed from the config."},
			{tf: "variant_strategies", api: "variantStrategies", kind: kJSON, desc: "Deprecated: use variants. Variant key -> strategy, as JSON. The server reads it as variants.<key>.strategy and still returns it for every variant that has a strategy of its own."},
			{tf: "variants", api: "variants", kind: kJSON, desc: "Per flag variant, as JSON (use jsonencode): what that arm changes in the slot, for example {treatment = {strategy = \"similar\", limit = 4, rules = {boost = []}}, holdout = {strategy = \"none\"}}. Fields are strategy, filters, rules, preferences, weights and limit; filters and rules replace key by key. Strategy none shows nothing (a holdout)."},
			{tf: "fallbacks", api: "fallbacks", kind: kStrings, desc: "Non-personal strategies tried in order when the slot's strategy finds nothing (trending, popular, newest, popular_in_segment, back_in_stock, price_dropped; at most 5). An empty list tries none. Unset: trending, popular, newest. A request's own fallbacks win."},
			{tf: "min_items", api: "minItems", kind: kNumber, desc: "Fewer items than this (at most limit) answers no items with fallback below_min. Unset: 0. A request's own minItems wins."},
			{tf: "top_up", api: "topUp", kind: kBool, desc: "true fills a list shorter than limit from the fallbacks; each added item is marked fallback. Unset: false. A request's own topUp wins."},
			{tf: "attribution", api: "attribution", kind: kJSON, def: "{\"clickWindowDays\":7,\"viewWindowDays\":1}", desc: "How long after a click or a view a purchase still counts for the slot, as JSON (use jsonencode): clickWindowDays 1-30 (default 7), viewWindowDays 0-30 (default 1; 0 turns view-through off)."},
			{tf: "goals", api: "goals", kind: kJSON, def: "[]", desc: "Events that count as a conversion of the slot besides a purchase, as JSON (use jsonencode), at most 10: [{event = \"item_saved\", match = \"item\"}, {event = \"seller_followed\", match = \"owner\"}]. Write match out: the API answers it with its default item."},
			{tf: "primary_goal", api: "primaryGoal", def: "click", desc: "The goal the report's lift is computed on: click, purchase or the event of one of the goals."},
			{tf: "paging", api: "paging", kind: kBool, desc: "true stores the ranked list of every first call (up to 1000 items) so nextCursor pages through it (RC-50). Unset: false. A request's own paging wins."},
			{tf: "mix", api: "mix", kind: kJSON, desc: "Blend of 2 to 5 strategies as JSON (use jsonencode): a list of {strategy, share, itemId, itemIds, segmentId}, interleaved by share and used instead of the slot's strategy (RC-58). A flag variant that maps to a strategy replaces it. A request's own strategy or mix wins. Leave it out for none."},
			{tf: "links", api: "links", kind: kJSON, desc: "Default of a recommend request's links as JSON (use jsonencode): true, or {onUnavailable = \"similar\" or \"original\", fallbackUrl = \"https://...\", ttlDays = 1-90, image = true}. Every item then gets a clickUrl (and imageUrl) that records the click and goes to the item, or to a similar one when it has sold; server callers only. Unset: none. A request's own links win."},
			{tf: "exposure", api: "exposure", kind: kJSON, desc: "The slot's exposure rule (RC-55) as JSON (use jsonencode): {field = \"owner\", maxShare = 0.2, minSample = 1000, explore = {share = 0.1, belowShown = 500, windowDays = 7}}. field is owner or brand; impressions are counted from recommendation_shown events. A value at or above maxShare (0 to 1) of today's impressions, once the slot has minSample of them (default 1000), moves behind the others, never removed. explore reserves round(share x limit) positions (at least 1 from limit 5), spread from position 3, for the newest items whose value was shown fewer than belowShown times in the last windowDays days (1-90, default 7); they are marked exploration. Unset: no rule."},
			{tf: "sponsored", api: "sponsored", kind: kJSON, desc: "Where the sponsored candidates a recommend request sends are placed in this slot (RC-69), as JSON (use jsonencode): {positions = [2, 6], minRelevance = 0.3, max = 2}. Positions are 1-based places in the answer (at most 10, each at most limit); minRelevance 0 to 1 (default 0.3); max at most the number of positions. The request brings the candidates. Unset: none."},
			{tf: "similarity", api: "similarity", kind: kJSON, desc: "Tunes the similar strategy (RC-61), as JSON (use jsonencode): {weights = {brand = 0.5, \"attributes.size\" = 1, price = 0.5}, mustMatch = [\"attributes.size\"], priceScale = 2}. A weight is -1 to 5 per field (taxonomy, category, brand, owner, price, attributes, department, gender, size, condition, color, material, attributes.<key>; negative is a penalty); a field left out keeps its default. mustMatch lists fields a candidate must share with the anchor (size compares through the size conversion table). Unset: the strategy's own scoring. A request's own similarity wins."},
		},
		id:     func(v vals) string { return sv(v, "name") },
		fromID: func(id string) vals { return vals{"name": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "catalogs/slots", nil, "name", sv(v, "name"))
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) { return put(ctx, c, v) },
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "catalogs/slots", q("name", sv(v, "name")), nil, nil)
		},
	}
}
