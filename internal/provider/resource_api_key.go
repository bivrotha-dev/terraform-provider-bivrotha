package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newApiKeyResource() resource.Resource {
	return &docResource{
		typ:  "api_key",
		desc: "The metadata of an API key (API-5, API-11): scopes, IP allow list, description, labels and test mode. The resource never creates a key and never holds a secret (it is shown once: `bivrotha keys issue`): create adopts the live key of the same name, destroy revokes it. Sensitive (DX-68): an approval is needed when the org gates keys.",
		fields: []field{
			{tf: "name", api: "name", required: true, desc: "The key's name; create adopts the live key of this name."},
			{tf: "description", api: "description", desc: "Free text."},
			{tf: "scopes", api: "scopes", kind: kStrings, desc: "Key scopes (ingest, read, ..., or a `source:`/`tag:` label)."},
			{tf: "allowed_ips", api: "allowedIps", kind: kStrings, desc: "IP addresses or CIDR ranges the key may be used from; empty = any."},
			{tf: "labels", api: "labels", kind: kJSON, desc: "Labels as JSON (use `jsonencode`)."},
			{tf: "test_mode", api: "testMode", kind: kBool, def: false, desc: "Every call made with the key is a test call."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "keys", nil, "id", sv(v, "$id"))
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			id := sv(v, "$id")
			if prior == nil {
				var rows []vals
				if err := c.Do(ctx, http.MethodGet, "keys", nil, nil, &rows); err != nil {
					return nil, err
				}
				newest := ""
				for _, r := range rows { // a rotation leaves the old key valid for its overlap: the newer one is the key
					if sv(r, "name") == sv(v, "name") && r["revokedAt"] == nil && sv(r, "createdAt") > newest {
						id, newest = sv(r, "id"), sv(r, "createdAt")
					}
				}
				if id == "" {
					return nil, fmt.Errorf("no live key named %q: issue it with `bivrotha keys issue`, the secret is shown once", sv(v, "name"))
				}
			}
			var out vals
			err := c.Do(ctx, http.MethodPatch, "keys/"+url.PathEscape(id), nil, without(v, "$id"), &out)
			if out == nil {
				out = vals{}
			}
			out["id"] = id
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "keys/"+url.PathEscape(sv(v, "$id")), nil, nil, nil)
		},
	}
}
