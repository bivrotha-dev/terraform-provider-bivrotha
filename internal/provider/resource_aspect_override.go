package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Aspect overrides (docs/concepts/aspects.md): this org's changes to one standard aspect, over /api/v1/aspects/{key}/override.

// aspectOverrideRow flattens an Aspect's override (nil when the org has none) and keeps its key.
func aspectOverrideRow(a vals) vals {
	o, _ := a["override"].(map[string]any)
	if o == nil {
		return nil
	}
	o["key"] = a["key"]
	return o
}

func withETag(row vals, h http.Header) vals {
	if row != nil {
		row["etag"] = h.Get("ETag")
	}
	return row
}

func newAspectOverrideResource() resource.Resource {
	path := func(v vals) string { return "aspects/" + url.PathEscape(sv(v, "key")) }
	return &docResource{
		typ: "aspect_override",
		desc: "This org's override of one standard aspect: disable it, relabel it, change its purposes or " +
			"explicit consent, its half-life, add enum values and value aliases, or keep it out of interest " +
			"inference. Every unset attribute keeps the standard value (the whole override is replaced on each " +
			"apply). Destroy removes the override. Needs a plan with aspect overrides (a 402 names the plan).",
		fields: []field{
			{tf: "key", api: "key", required: true, replace: true, desc: "Aspect key (domain.name), e.g. demographics.age_band."},
			{tf: "disabled", api: "disabled", kind: kBool, def: false, desc: "Turn the aspect off for this org."},
			{tf: "label", api: "label", desc: "Label shown instead of the standard one."},
			{tf: "purposes", api: "purposes", kind: kStrings, desc: "Purposes instead of the standard ones."},
			{tf: "explicit_consent", api: "explicitConsent", kind: kBool, desc: "Require explicit consent (special categories always do)."},
			{tf: "half_life_days", api: "halfLifeDays", kind: kNumber, desc: "Days for the value's confidence to halve (1 to 3650). A sensitive or special-category aspect can only be shortened."},
			{tf: "extra_values", api: "extraValues", kind: kStrings, desc: "Members this org adds to an enum or multi_enum aspect (a-z, 0-9, _; up to 100)."},
			{tf: "value_aliases", api: "valueAliases", kind: kJSON, desc: "JSON object (use jsonencode): your spelling (lower-case) to the value it means, a standard value or one of extra_values. Matched case-insensitively."},
			{tf: "inferable", api: "inferable", kind: kBool, desc: "false keeps the value stored and usable in audiences but out of interest inference. Unset = true."},
			{tf: "etag", api: "etag", computed: true, desc: "ETag of the aspect when last read; sent as If-Match on change and destroy."},
			{tf: "updated_at", api: "updatedAt", computed: true, desc: "When the override last changed."},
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
			return withETag(aspectOverrideRow(a), h), nil
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			if m, _ := v["valueAliases"].(map[string]any); m != nil {
				for k := range m {
					if k != strings.ToLower(k) {
						return nil, fmt.Errorf("value_aliases key %q must be lower-case (the API stores aliases lower-cased)", k)
					}
				}
			}
			body := vals{"disabled": v["disabled"] == true, "label": v["label"], "purposes": v["purposes"], "explicitConsent": v["explicitConsent"],
				"halfLifeDays": v["halfLifeDays"], "extraValues": v["extraValues"], "valueAliases": v["valueAliases"], "inferable": v["inferable"]}
			var a vals
			h, err := c.send(ctx, http.MethodPut, path(v)+"/override", nil, body, &a, sv(prior, "etag"))
			if err != nil {
				return nil, err
			}
			if row := aspectOverrideRow(a); row != nil {
				return withETag(row, h), nil
			}
			return nil, fmt.Errorf("aspect %s: override saved but the API returned none", sv(v, "key"))
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			_, err := c.send(ctx, http.MethodDelete, path(v)+"/override", nil, nil, nil, sv(v, "etag"))
			return err
		},
	}
}
