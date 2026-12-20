package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Aspect domain overrides (docs/concepts/aspects.md, "Restricted domains"): this org's setting for a whole
// aspect domain, over /api/v1/aspects/domains/{domain}/override. The list endpoint carries the setting.

func newAspectDomainOverrideResource() resource.Resource {
	path := func(v vals) string { return "aspects/domains/" + url.PathEscape(sv(v, "domain")) + "/override" }
	return &docResource{
		typ: "aspect_domain_override",
		desc: "This org's setting for a whole aspect domain: switch the domain off, set the purposes of every " +
			"aspect of it that has no override of its own, or open a restricted domain (risk_fraud, trust_safety) " +
			"to personalisation as its controller. A restricted domain is kept for security and analytics; " +
			"personalization lets it enter lookalike vectors and affinities, and purposes must also list " +
			"personalization_site for audiences, journeys, predictions and flags to read it for personalisation. " +
			"The whole setting is replaced on each apply. Destroy removes it: the standard purposes apply again.",
		fields: []field{
			{tf: "domain", api: "domain", required: true, replace: true, desc: "The aspect domain, e.g. risk_fraud."},
			{tf: "disabled", api: "disabled", kind: kBool, def: false, desc: "Turn the whole domain off for this org: no aspect of it is read from events, stored or computed."},
			{tf: "purposes", api: "purposes", kind: kStrings, desc: "Purposes of every aspect of the domain without an override of its own (security, analytics, personalization_site, ...). Unset = the standard ones."},
			{tf: "personalization", api: "personalization", kind: kBool, def: false, desc: "true lets a restricted domain enter lookalike vectors, aspect affinities and propagation."},
			{tf: "updated_at", api: "updatedAt", computed: true, desc: "When the setting last changed."},
		},
		id:     func(v vals) string { return sv(v, "domain") },
		fromID: func(id string) vals { return vals{"domain": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var page struct {
				Items []vals `json:"items"`
			}
			if _, err := c.send(ctx, http.MethodGet, "aspects/domains", nil, nil, &page, ""); err != nil {
				return nil, err
			}
			for _, d := range page.Items {
				if d["domain"] != sv(v, "domain") {
					continue
				}
				o, _ := d["override"].(map[string]any)
				if o == nil {
					return nil, nil
				}
				o["domain"] = d["domain"]
				return o, nil
			}
			return nil, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{"disabled": v["disabled"] == true, "purposes": v["purposes"], "personalization": v["personalization"] == true}
			var row vals
			if _, err := c.send(ctx, http.MethodPut, path(v), nil, body, &row, ""); err != nil {
				return nil, err
			}
			row["domain"] = sv(v, "domain")
			return row, nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			_, err := c.send(ctx, http.MethodDelete, path(v), nil, nil, nil, "")
			return err
		},
	}
}
