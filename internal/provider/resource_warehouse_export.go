package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newWarehouseExportResource() resource.Resource {
	return &docResource{
		typ:  "warehouse_export",
		desc: "A scheduled warehouse export (PRO-13, WH-2). Only `active` and `on_erasure` change in place; any design change replaces it (the next run starts from the beginning of the dataset).",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Export name."},
			{tf: "connection_id", api: "connectionId", required: true, replace: true, desc: "Warehouse connection id."},
			{tf: "dataset", api: "dataset", required: true, replace: true, desc: "events, profiles, audience_membership, consent_receipts, event_changes, erasures or prediction_scores."},
			{tf: "format", api: "format", def: "ndjson.gz", replace: true, desc: "ndjson.gz, csv or parquet (typed columns, see the export schemas)."},
			{tf: "partition", api: "partition", replace: true, desc: "dt (one folder per UTC day, the API default for a new export) or none."},
			{tf: "prefix", api: "prefix", def: "", replace: true, desc: "Object key prefix."},
			{tf: "purpose", api: "purpose", replace: true, desc: "Consent purpose the export runs under."},
			{tf: "interval_seconds", api: "intervalSeconds", kind: kNumber, replace: true, desc: "Run interval in seconds."},
			{tf: "active", api: "active", kind: kBool, def: true, desc: "Whether the export runs."},
			{tf: "on_erasure", api: "onErasure", def: "forward", desc: "forward: each run also writes `_erasures/<run>.ndjson.gz` with the people erased or restricted since the last run; none: the export is listed in the request's evidence as not called."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "warehouse/exports", nil, "id", sv(v, "$id"))
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			if prior != nil {
				id := sv(prior, "$id")
				return vals{"id": id}, c.Do(ctx, http.MethodPatch, "warehouse/exports/"+id, nil, vals{"active": v["active"], "onErasure": v["onErasure"]}, nil)
			}
			var out vals
			if err := c.Do(ctx, http.MethodPost, "warehouse/exports", nil, without(v, "active"), &out); err != nil {
				return nil, err
			}
			if a, ok := v["active"].(bool); ok && !a {
				err := c.Do(ctx, http.MethodPatch, "warehouse/exports/"+sv(out, "id"), nil, vals{"active": false}, nil)
				return out, err
			}
			return out, nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "warehouse/exports/"+sv(v, "$id"), nil, nil, nil)
		},
	}
}
