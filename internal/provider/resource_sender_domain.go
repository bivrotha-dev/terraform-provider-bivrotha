package provider

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newSenderDomainResource() resource.Resource {
	return &docResource{
		typ:  "sender_domain",
		desc: "A domain the org's privacy mail and invitations are sent from (OP-103). Creating it registers the domain with the mail provider and returns the DNS records to publish; publish them, and the domain is verified (the resource reads `status` back). Any change recreates it.",
		fields: []field{
			{tf: "domain", api: "domain", required: true, replace: true, desc: "The domain, e.g. `mail.example.com`."},
			{tf: "from_local", api: "fromLocal", replace: true, desc: "The part before the @ of the sender address; default `privacy`."},
			{tf: "status", api: "status", computed: true, desc: "`pending`, `verified` or `failed`."},
		},
		id:     func(v vals) string { return strings.ToLower(sv(v, "domain")) },
		fromID: func(id string) vals { return vals{"domain": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r vals
			path := "sender-domains/" + url.PathEscape(sv(v, "domain"))
			if err := c.Do(ctx, http.MethodGet, path, nil, nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			// a domain still waiting on its DNS records is checked again, so `status` turns verified
			// on the apply after the records were published
			if sv(r, "status") == "pending" {
				if err := c.Do(ctx, http.MethodPost, path+"/verify", nil, nil, &r); err != nil {
					return nil, err
				}
			}
			return r, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := without(v, "status")
			body["orgId"] = c.Org
			var r vals
			if err := c.Do(ctx, http.MethodPost, "sender-domains", nil, body, &r); err != nil {
				return nil, err
			}
			return r, nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "sender-domains/"+url.PathEscape(sv(v, "domain")), nil, nil, nil)
		},
	}
}
