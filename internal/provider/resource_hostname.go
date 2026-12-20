package provider

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newHostnameResource() resource.Resource {
	return &docResource{
		typ:  "hostname",
		desc: "A custom hostname (EDGE-10): your own subdomain pointed at the edge, with a certificate the provider issues. Any change recreates it, which issues a new certificate; point the CNAME again if the target changed.",
		fields: []field{
			{tf: "hostname", api: "hostname", required: true, replace: true, desc: "The hostname, e.g. `data.example.com`."},
			{tf: "property_id", api: "propertyId", replace: true, desc: "Property the hostname serves; unset = the org."},
			{tf: "region", api: "region", replace: true, desc: "Region the traffic is served from."},
			{tf: "purpose", api: "purpose", replace: true, desc: "What the hostname is for: `edge` (or `collection`, the default) serves first-party collection on the edge, `pages` serves the preference centre at `/` and the rights portal at `/rights` in the org's branding (a verified organization; one on Free and Growth), `preference_centre` serves the preference centre only."},
			{tf: "status", api: "status", computed: true, desc: "Verification and certificate status, from the provider."},
		},
		id:     func(v vals) string { return strings.ToLower(sv(v, "hostname")) },
		fromID: func(id string) vals { return vals{"hostname": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r struct {
				Hostnames []vals `json:"hostnames"`
			}
			if err := c.Do(ctx, http.MethodGet, "hostnames", nil, nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			for _, row := range r.Hostnames {
				if strings.EqualFold(sv(row, "hostname"), sv(v, "hostname")) {
					return row, nil
				}
			}
			return nil, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := without(v, "status")
			body["orgId"] = c.Org
			return nil, c.Do(ctx, http.MethodPost, "hostnames", nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "hostnames/"+url.PathEscape(sv(v, "hostname")), nil, nil, nil)
		},
	}
}
