package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newWarehouseConnectionResource() resource.Resource {
	return &docResource{
		typ:  "warehouse_connection",
		desc: "A self-serve warehouse connection (WH-1). Secrets are sealed server-side and never read back; changing them rotates them in place. Other changes replace the connection (refused while a model or export uses it).",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Connection name."},
			{tf: "driver", api: "driver", required: true, replace: true, desc: "postgres, mysql, bigquery, snowflake, databricks, s3, gcs or azure."},
			{tf: "config", api: "config", kind: kJSON, def: "{}", replace: true, desc: "Non-secret settings as a JSON object of strings (bucket, region, project...)."},
			{tf: "secrets", api: "secrets", kind: kJSON, required: true, sensitive: true, writeOnly: true, desc: "Secret values as a JSON object of strings (dsn, password, key...)."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "warehouse/connections", nil, "id", sv(v, "$id"))
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			if prior != nil { // only secrets change in place (the rest forces replacement)
				return vals{"id": sv(prior, "$id")}, c.Do(ctx, http.MethodPut, "warehouse/connections/"+sv(prior, "$id"), nil, vals{"secrets": v["secrets"]}, nil)
			}
			var out vals
			err := c.Do(ctx, http.MethodPost, "warehouse/connections", nil, without(v), &out)
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "warehouse/connections/"+sv(v, "$id"), nil, nil, nil)
		},
	}
}
