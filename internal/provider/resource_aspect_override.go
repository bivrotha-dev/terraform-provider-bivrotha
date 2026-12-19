package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Aspect overrides (docs/aspects.md): this org's changes to one standard aspect, over /api/v1/aspects/{key}/override.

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
		desc: "This org's override of one standard aspect: disable it, relabel it, or change its purposes or " +
			"explicit consent. Unset label, purposes and explicit_consent keep the standard value. Destroy removes " +
			"the override. Needs a plan with aspect overrides (a 402 names the plan).",
		fields: []field{
			{tf: "key", api: "key", required: true, replace: true, desc: "Aspect key (domain.name), e.g. demographics.age_band."},
			{tf: "disabled", api: "disabled", kind: kBool, def: false, desc: "Turn the aspect off for this org."},
			{tf: "label", api: "label", desc: "Label shown instead of the standard one."},
			{tf: "purposes", api: "purposes", kind: kStrings, desc: "Purposes instead of the standard ones."},
			{tf: "explicit_consent", api: "explicitConsent", kind: kBool, desc: "Require explicit consent (special categories always do)."},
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
			body := vals{"disabled": v["disabled"] == true, "label": v["label"], "purposes": v["purposes"], "explicitConsent": v["explicitConsent"]}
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
