package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newConnectorSourceResource() resource.Resource {
	return &docResource{
		typ:  "connector_source",
		desc: "An inbound connector source (a platform webhook mapped by a catalog connector). Secrets are sealed server-side and never read back. Any change re-registers it.",
		fields: []field{
			{tf: "connector", api: "connector", required: true, replace: true, desc: "Connector id from the published connector catalog (GET /api/v1/connectors/catalog), e.g. generic."},
			{tf: "source_key", api: "sourceKey", required: true, replace: true, desc: "Account or shop identifier."},
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property the events land in."},
			{tf: "secret", api: "secret", required: true, sensitive: true, writeOnly: true, replace: true, desc: "Webhook signing secret."},
			{tf: "api_token", api: "apiToken", sensitive: true, writeOnly: true, replace: true, desc: "API token for backfills."},
			{tf: "purposes", api: "purposes", kind: kStrings, replace: true, desc: "PURPOSE_* the events carry."},
			{tf: "mapping", api: "mapping", kind: kJSON, writeOnly: true, replace: true, desc: "Field mapping as a JSON object."},
		},
		id:     func(v vals) string { return sv(v, "connector") + "/" + sv(v, "sourceKey") },
		fromID: func(id string) vals { p := splitID(id, 2); return vals{"connector": p[0], "sourceKey": p[1]} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var rows []vals
			if err := c.Do(ctx, http.MethodGet, "connectors", nil, nil, &rows); err != nil {
				return nil, err
			}
			for _, r := range rows {
				if sv(r, "connector") == sv(v, "connector") && sv(r, "sourceKey") == sv(v, "sourceKey") && r["disabled"] != true {
					return r, nil
				}
			}
			return nil, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{"orgId": c.Org}
			for k, x := range v {
				if k != "$id" {
					body[k] = x
				}
			}
			return nil, c.Do(ctx, http.MethodPost, "connectors", nil, body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "connectors/"+url.PathEscape(sv(v, "connector"))+"/"+url.PathEscape(sv(v, "sourceKey")), nil, nil, nil)
		},
	}
}
