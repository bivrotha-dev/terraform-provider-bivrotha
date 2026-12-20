package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newWarehouseModelResource() resource.Resource {
	return &docResource{
		typ:  "warehouse_model",
		desc: "A warehouse sync model (rows of a query become events). Any change replaces the model.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Model name."},
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property the events land in."},
			{tf: "driver", api: "driver", required: true, replace: true, desc: "postgres, mysql, bigquery, snowflake or databricks."},
			{tf: "connection_id", api: "connectionId", replace: true, desc: "Self-serve warehouse connection (sealed credentials) to pull from."},
			{tf: "dsn_env", api: "dsnEnv", replace: true, desc: "Deprecated, operator-only: name of a BV_WH_* env var; refused unless the operator enables it. Use connection_id."},
			{tf: "query", api: "query", required: true, replace: true, desc: "SQL query."},
			{tf: "primary_key", api: "primaryKey", kind: kStrings, required: true, replace: true, desc: "Primary key columns."},
			{tf: "watermark_column", api: "watermarkColumn", replace: true, desc: "Incremental sync column."},
			{tf: "interval_seconds", api: "intervalSeconds", kind: kNumber, def: 3600.0, desc: "Sync interval."},
			{tf: "mapping", api: "mapping", kind: kJSON, required: true, replace: true, desc: "Column mapping as JSON: subjectColumn, timeColumn, purposes and `target` (events by default; traits, preferences, consent, audience_members, groups, external_ids, refunds or catalog), each target with its own columns."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "warehouse/models", nil, "id", sv(v, "$id"))
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			if prior != nil { // only interval_seconds updates in place, and the API has no update: replace
				if err := c.Do(ctx, http.MethodDelete, "warehouse/models", q("id", sv(prior, "$id")), nil, nil); err != nil && !isNotFound(err) {
					return nil, err
				}
			}
			body := vals{}
			for k, x := range v {
				if k != "$id" {
					body[k] = x
				}
			}
			var out vals
			err := c.Do(ctx, http.MethodPost, "warehouse/models", nil, body, &out)
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "warehouse/models", q("id", sv(v, "$id")), nil, nil)
		},
	}
}
