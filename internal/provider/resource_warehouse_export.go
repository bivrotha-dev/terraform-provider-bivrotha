package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newWarehouseExportResource() resource.Resource {
	return &docResource{
		typ:  "warehouse_export",
		desc: "A scheduled warehouse export (PRO-13, WH-2). Only `active`, `on_erasure` and `contract_version` change in place; any design change replaces it (the next run starts from the beginning of the dataset).",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Export name."},
			{tf: "connection_id", api: "connectionId", required: true, replace: true, desc: "Warehouse connection id."},
			{tf: "dataset", api: "dataset", required: true, replace: true, desc: "events, profiles, audience_membership, consent_receipts, event_changes, erasures, identity_changes or prediction_scores."},
			{tf: "format", api: "format", def: "ndjson.gz", replace: true, desc: "ndjson.gz, csv or parquet (typed columns, see the export schemas)."},
			{tf: "partition", api: "partition", replace: true, desc: "dt (one folder per UTC day, the API default for a new export) or none."},
			{tf: "prefix", api: "prefix", def: "", replace: true, desc: "Object key prefix."},
			{tf: "purpose", api: "purpose", replace: true, desc: "Consent purpose the export runs under."},
			{tf: "interval_seconds", api: "intervalSeconds", kind: kNumber, replace: true, desc: "Run interval in seconds."},
			{tf: "active", api: "active", kind: kBool, def: true, desc: "Whether the export runs."},
			{tf: "on_erasure", api: "onErasure", def: "forward", desc: "forward: each run also writes `_erasures/<run>.ndjson.gz` with the people erased or restricted since the last run; none: the export is listed in the request's evidence as not called."},
			{tf: "include", api: "include", kind: kStrings, replace: true, desc: "profiles only: the sections each row holds (traits, aspects, preferences, interests, segments, predictions, computed, state, identities, consent, activity, affinities). Left out: traits, preferences, identities, consent, activity. Values from the network are never written."},
			{tf: "kinds", api: "kinds", kind: kStrings, replace: true, desc: "profile_changes only (PF-108): the change kinds the export carries, at most 40; left out, every kind. Any other dataset answers 400."},
			{tf: "include_derived", api: "includeDerived", kind: kBool, replace: true, desc: "profiles only: also write values the platform worked out (class C). Default false."},
			{tf: "contract_version", api: "contractVersion", kind: kNumber, desc: "The column contract the files follow (GET /warehouse/exports/contracts). Left out, a new export takes the dataset's current version. Changing it moves the export to that version from its next run."},
			{tf: "csv_formula_guard", api: "csvFormulaGuard", kind: kBool, replace: true, desc: "CSV, contract version 2 and later: prefix a text cell that starts with = + - @ tab or CR with an apostrophe. Default true; turn off for a load into a warehouse."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			row, err := c.findIn(ctx, "warehouse/exports", nil, "id", sv(v, "$id"))
			if row != nil {
				// the API reports the pinned contract as {version, current, sunsetAt}
				if ct, ok := row["contract"].(map[string]any); ok {
					row["contractVersion"] = ct["version"]
				}
			}
			return row, err
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			if prior != nil {
				id := sv(prior, "$id")
				patch := vals{"active": v["active"], "onErasure": v["onErasure"]}
				if cv, ok := v["contractVersion"]; ok {
					patch["contractVersion"] = cv
				}
				return vals{"id": id}, c.Do(ctx, http.MethodPatch, "warehouse/exports/"+id, nil, patch, nil)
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
