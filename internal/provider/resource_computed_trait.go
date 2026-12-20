package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newComputedTraitResource() resource.Resource {
	return &docResource{
		typ:  "computed_trait",
		desc: "A computed trait (PRO-11): a counter or aggregate over events, returned on the profile.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Trait name (^[a-z][a-z0-9_]{0,63}$)."},
			{tf: "event", api: "event", desc: "Event name; required except for a ratio, a formula and a completeness set, and not with events."},
			{tf: "events", api: "events", kind: kJSON, desc: "JSON list of 1-10 event names counted together, instead of event (* stands alone)."},
			{tf: "formula", api: "formula", desc: "agg formula only: + - * / and parentheses over the names of other number traits (at most 10, 256 characters), e.g. sales_30d / listings_30d. No event, window or other setting."},
			{tf: "where", api: "where", kind: kJSON, def: "[]", desc: "JSON list of {path, op, value}."},
			{tf: "field", api: "property", desc: "Event field aggregated (needed except for count and last_at)."},
			{tf: "window", api: "window", kind: kJSON, desc: "JSON window in place of window_days: {\"type\":\"calendar_month\"} (the month so far), {\"type\":\"period\",\"start_trait\":\"billing.period_start\"} (since the date a trait holds) or {\"type\":\"rolling\",\"days\":30}. Counted in UTC day buckets, so at most 366 days back."},
			{tf: "expr", api: "expr", desc: "agg expr only: a formula over other computed traits and trait:<path> values, such as used / trait:limits.crossposts or days_until(trait:billing.period_end); min() and max() are allowed. A missing operand or a zero divisor gives no value, never 0."},
			{tf: "aspect", api: "aspect", desc: "Also write the value to this number, ratio or score aspect as a derived aspect."},
			{tf: "agg", api: "agg", required: true, desc: "Aggregate (count, sum, avg, min, max, first, last, last_at, first_at, days_since_last, distinct_days, unique_count, most_frequent, top_k, ratio, completeness, formula, expr)."},
			{tf: "window_days", api: "windowDays", kind: kNumber, desc: "Window, 1-366 days. Leave it out (without window) for the lifetime: every event since the trait was defined, history included. Not for a ratio, a formula, an expr and a completeness set."},
			{tf: "group_by", api: "groupBy", desc: "count, sum, avg, min, max or most_frequent per value of this event field; read one key as the trait <name>.<key>."},
			{tf: "max_keys", api: "maxKeys", kind: kNumber, desc: "Keys kept with group_by, 1-50 (default 20); the rest add up under _other."},
			{tf: "k", api: "k", kind: kNumber, desc: "top_k: how many values it reports, 1-20 (default 5)."},
			{tf: "ratio", api: "ratio", kind: kJSON, desc: "agg ratio only: JSON {numerator, denominator}, the names of two other traits (per key when both have the same group_by)."},
			{tf: "currency", api: "currency", desc: "sum, avg, min, max, first or last over an amount: keep only amounts in this currency (ISO 4217, upper case). Without it the value exists only while every event in the window has one currency."},
			{tf: "convert", api: "convert", kind: kBool, desc: "With currency: convert amounts in other currencies at the rate of the day of each event (approximate)."},
			{tf: "net", api: "net", kind: kBool, desc: "Net of refunds: refunds are taken off the amount of their purchase (sum, avg, min, max, first or last over a field)."},
			{tf: "property_ids", api: "propertyIds", kind: kJSON, desc: "JSON list (jsonencode) of 1-20 property ids: count only the events of these properties."},
			{tf: "source_names", api: "sourceNames", kind: kJSON, desc: "JSON list (jsonencode) of 1-20 source names: count only the events these sources sent."},
			{tf: "aspect", api: "aspect", desc: "Standard aspect key the result is written to as a derived value; the aspect's type must fit the aggregate."},
			{tf: "unit", api: "unit", def: "person", desc: "What is counted: person (default) or group, the events that name a group (groupId), kept in the group's own profile."},
			{tf: "group_kind", api: "groupKind", desc: "Kind of group; required when unit is group (^[a-z][a-z0-9_]{0,31}$)."},
			{tf: "notify", api: "notify", kind: kJSON, desc: "JSON list of {op, value} (op gte or lte, at most 8): the thresholds at which the trait writes a computed_crossed change. A number aggregate only."},
		},
		id:     func(v vals) string { return sv(v, "name") },
		fromID: func(id string) vals { return vals{"name": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "computed-traits", nil, "name", sv(v, "name"))
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := without(v)
			// no window is the lifetime, which the API takes as null (a counted trait must say its window)
			switch sv(v, "agg") {
			case "ratio", "formula", "expr", "completeness":
			default:
				_, hasWindow := body["window"]
				if _, ok := body["windowDays"]; !ok && !hasWindow {
					body["windowDays"] = nil
				}
			}
			return nil, c.Do(ctx, http.MethodPut, "computed-traits", nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "computed-traits", q("name", sv(v, "name")), nil, nil)
		},
	}
}
