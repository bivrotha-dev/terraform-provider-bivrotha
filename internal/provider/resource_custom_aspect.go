package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Custom aspects (docs/concepts/aspects.md): the aspects this org defines for itself, named x.<name>,
// over /api/v1/aspects/custom/{key}.

func newCustomAspectResource() resource.Resource {
	path := func(v vals) string { return "aspects/custom/" + url.PathEscape(sv(v, "key")) }
	return &docResource{
		typ: "custom_aspect",
		desc: "An aspect this org defines for itself, in the namespace x.<name>. It gets what a standard aspect gets " +
			"(type check, purposes, consent, decay, explain, audiences, lookalike) but stays inside the org: it never " +
			"carries a network or licensing purpose. The whole aspect is replaced on each apply; the type cannot change " +
			"(changing it recreates the aspect). Destroy stops the mapping; stored values stay on profiles as plain traits.",
		fields: []field{
			{tf: "key", api: "key", required: true, replace: true, desc: "Aspect key, x.<name> (a-z, 0-9, _; the name is 64 characters at most)."},
			{tf: "label", api: "label", required: true, desc: "Label shown in the dashboard."},
			{tf: "type", api: "type", required: true, replace: true, desc: "Value type: string, integer, number, boolean, date, datetime, enum, multi_enum, money, ratio, score, range, array, map, object, id or entity_list."},
			{tf: "description", api: "description", desc: "What the value is."},
			{tf: "values", api: "values", kind: kStrings, desc: "Members of an enum or multi_enum aspect (a-z, 0-9, _)."},
			{tf: "unit", api: "unit", desc: "Unit of a numeric value, for display."},
			{tf: "cardinality", api: "cardinality", desc: "one or many."},
			{tf: "pii", api: "pii", desc: "none, indirect or direct."},
			{tf: "sensitivity", api: "sensitivity", desc: "standard, personal, sensitive or special. A special-category aspect needs a category and always requires explicit consent."},
			{tf: "category", api: "category", desc: "The special category, required with sensitivity special."},
			{tf: "explicit_consent", api: "explicitConsent", kind: kBool, desc: "Require explicit consent."},
			{tf: "sources", api: "sources", kind: kStrings, desc: "Where values come from: declared, observed, inferred, derived, third_party, system, measured. Default observed."},
			{tf: "half_life_days", api: "halfLifeDays", kind: kNumber, desc: "Days for the value's confidence to halve (1 to 3650). Unset = no decay."},
			{tf: "purposes", api: "purposes", kind: kStrings, desc: "Purposes the value may be used for (never a network or licensing purpose). Default by sensitivity."},
			{tf: "relations", api: "relations", kind: kJSON, desc: "JSON list (use jsonencode) of {type, to, weight}: the relations to standard aspects or other x.<name> aspects of the org. correlates_with, influences and predicts need a weight in [-1, 1]."},
			{tf: "inferable", api: "inferable", kind: kBool, desc: "false keeps the value out of interest inference. Unset = true."},
			{tf: "etag", api: "etag", computed: true, desc: "ETag of the aspect when last read; sent as If-Match on change and destroy."},
			{tf: "updated_at", api: "updatedAt", computed: true, desc: "When the aspect last changed."},
		},
		id:     func(v vals) string { return sv(v, "key") },
		fromID: func(id string) vals { return vals{"key": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var a vals
			h, err := c.send(ctx, http.MethodGet, path(v), nil, nil, &a, "")
			if err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			return withETag(a, h), nil
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			var a vals
			h, err := c.send(ctx, http.MethodPut, path(v), nil, without(v, "key", "etag", "updatedAt"), &a, sv(prior, "etag"))
			if err != nil {
				return nil, err
			}
			return withETag(a, h), nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			_, err := c.send(ctx, http.MethodDelete, path(v), nil, nil, nil, sv(v, "etag"))
			return err
		},
	}
}
