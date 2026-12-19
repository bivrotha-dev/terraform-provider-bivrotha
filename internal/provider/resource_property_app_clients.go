package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func appClientsPath(propertyID string) string {
	return "properties/" + url.PathEscape(propertyID) + "/app-clients"
}

func newPropertyAppClientsResource() resource.Resource {
	return &docResource{
		typ: "property_app_clients",
		desc: "The native apps of a property and what a public-key call with no Origin must prove (CS-80). " +
			"app_write_mode is open (nothing), visitor_token (every write carries a visitor token minted for its " +
			"anonymous id) or attested (every call carries an app token issued after the platform attested the " +
			"install). app_clients is the whole list of apps. Destroy sets the mode back to open and removes the " +
			"apps. A prod property needs the environment confirmed: set confirm_environment = \"prod\" on the provider.",
		fields: []field{
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property id."},
			{tf: "app_write_mode", api: "mode", def: "visitor_token", desc: "open, visitor_token (default) or attested."},
			{tf: "app_clients", api: "clients", kind: kJSON, sensitive: true, writeOnly: true,
				desc: "JSON list (use jsonencode) of {platform: ios|android|other, appId, attestation?: {provider: ios_attest|android_integrity, teamId?, credential?}}. " +
					"A credential (the android service account key) is sealed by the API and never read back, so it is not compared; leave it out to keep the stored one."},
		},
		id:     func(v vals) string { return sv(v, "propertyId") },
		fromID: func(id string) vals { return vals{"propertyId": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var doc struct {
				Mode string `json:"mode"`
			}
			if err := c.Do(ctx, http.MethodGet, appClientsPath(sv(v, "propertyId")), q("orgId", c.Org), nil, &doc); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			return vals{"propertyId": sv(v, "propertyId"), "mode": doc.Mode}, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			clients, ok := v["clients"]
			if !ok {
				clients = []any{}
			}
			mode := sv(v, "mode")
			if mode == "" {
				mode = "visitor_token"
			}
			body := vals{"orgId": c.Org, "mode": mode, "clients": clients}
			return nil, c.Do(ctx, http.MethodPut, appClientsPath(sv(v, "propertyId")), nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			body := vals{"orgId": c.Org, "mode": "open", "clients": []any{}}
			return c.Do(ctx, http.MethodPut, appClientsPath(sv(v, "propertyId")), nil, body, nil)
		},
	}
}
