package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// newExplainTemplateResource: one explanation sentence of an org (MK-98): the text a person is shown
// for one code in one locale, in place of the shipped one.
func newExplainTemplateResource() resource.Resource {
	return &docResource{
		typ: "explain_template",
		desc: "The org's own explanation sentence for one code in one locale (MK-98): what a person is shown for " +
			"explain=display profile reads, and as the reason text of recommendations asked with a locale. A text is " +
			"at most 300 characters and may use only the {placeholders} its code allows (GET /explain-templates lists " +
			"them; another one is a 422 invalid_template). Destroy restores the shipped sentence.",
		fields: []field{
			{tf: "locale", api: "locale", required: true, replace: true, desc: "en, es, fr, de, it, pt, nl or ja."},
			{tf: "code", api: "code", required: true, replace: true, desc: "interest_events, interest_network, pref_stated, pref_inferred, segment_member, prediction, computed, aspect_derived, aspect_implied, aspect_affinity, or rec.<reason code> such as rec.popular."},
			{tf: "other", api: "other", required: true, desc: "The sentence; for a code that names a count, the form for every count but one."},
			{tf: "one", api: "one", desc: "The sentence for a count of one; only for a code that names a count (interest_events, rec.interest_counted)."},
		},
		id:     func(v vals) string { return sv(v, "locale") + "/" + sv(v, "code") },
		fromID: func(id string) vals { p := splitID(id, 2); return vals{"locale": p[0], "code": p[1]} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r struct {
				Templates []struct {
					Code     string `json:"code"`
					Override *struct {
						One   string `json:"one"`
						Other string `json:"other"`
					} `json:"override"`
				} `json:"templates"`
			}
			if err := c.Do(ctx, http.MethodGet, "explain-templates", q("locale", sv(v, "locale")), nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			for _, t := range r.Templates {
				if t.Code != sv(v, "code") || t.Override == nil {
					continue
				}
				out := vals{"locale": sv(v, "locale"), "code": t.Code, "other": t.Override.Other}
				if t.Override.One != "" {
					out["one"] = t.Override.One
				}
				return out, nil
			}
			return nil, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			var text any = sv(v, "other")
			if one := sv(v, "one"); one != "" {
				text = vals{"one": one, "other": sv(v, "other")}
			}
			body := vals{
				"orgId":     c.Org,
				"locale":    sv(v, "locale"),
				"templates": vals{sv(v, "code"): text},
			}
			return nil, c.Do(ctx, http.MethodPut, "explain-templates", nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "explain-templates", url.Values{
				"locale": {sv(v, "locale")},
				"code":   {sv(v, "code")},
			}, nil, nil)
		},
	}
}
