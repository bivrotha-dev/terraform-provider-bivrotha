package provider

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// A schedule of account exports (OP-73): POST /account/exports with schedule.intervalSeconds queues an
// export now and again every interval, to the bucket of a warehouse connection or to the platform
// bucket. The API has no update for a schedule, so every argument recreates it; destroying it stops
// the schedule (runs already written stay in the bucket).

// exportScheduleRow flattens a GET /account/exports/{id} answer to the resource's fields, and is nil
// when the schedule has been stopped.
func exportScheduleRow(out vals) vals {
	s, _ := out["schedule"].(map[string]any)
	if s == nil || s["active"] != true {
		return nil
	}
	row := vals{"id": out["id"], "scope": out["scope"], "tables": out["tables"], "since": out["since"],
		"connectionId": out["connectionId"], "prefix": out["prefix"],
		"intervalSeconds": s["intervalSeconds"], "nextRunAt": s["nextRunAt"]}
	return row
}

func newAccountExportScheduleResource() resource.Resource {
	return &docResource{
		typ: "account_export_schedule",
		desc: "A schedule of account exports: everything the organisation has stored (or its configuration or " +
			"collected data), one gzip file per table with a checksum and a manifest, written to the bucket of a " +
			"warehouse connection every interval. With since set, each run starts where the previous one was " +
			"queued, so the bucket stays up to date. Any change recreates the schedule; destroying it stops the " +
			"schedule and keeps what was written.",
		fields: []field{
			{tf: "scope", api: "scope", def: "all", replace: true, desc: "config, data or all."},
			{tf: "tables", api: "tables", kind: kStrings, replace: true, desc: "Tables to export; default every table of the scope. The list is fixed when the schedule is created."},
			{tf: "since", api: "since", replace: true, desc: "RFC 3339 time: the first run exports only rows changed on or after it."},
			{tf: "connection_id", api: "connectionId", required: true, replace: true, desc: "Id of an s3, gcs or azure warehouse connection the files are written to."},
			{tf: "prefix", api: "prefix", replace: true, desc: "Path inside the bucket; each run writes to <prefix>/<exportId>/."},
			{tf: "interval_seconds", api: "intervalSeconds", kind: kNumber, required: true, replace: true, desc: "Seconds between runs, 3600-2592000."},
			{tf: "next_run_at", api: "nextRunAt", computed: true, desc: "When the next run is queued."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var out vals
			if err := c.Do(ctx, http.MethodGet, "account/exports/"+url.PathEscape(sv(v, "$id")), nil, nil, &out); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			return exportScheduleRow(out), nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			body := vals{"scope": v["scope"], "connectionId": v["connectionId"], "schedule": vals{"intervalSeconds": v["intervalSeconds"]}}
			for _, k := range []string{"tables", "since", "prefix"} {
				if x, ok := v[k]; ok && x != nil && x != "" {
					body[k] = x
				}
			}
			var out vals
			if err := c.Do(ctx, http.MethodPost, "account/exports", nil, body, &out); err != nil {
				return nil, err
			}
			return exportScheduleRow(out), nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			err := c.Do(ctx, http.MethodDelete, "account/exports/"+url.PathEscape(sv(v, "$id")), nil, nil, nil)
			// 404: gone; 409: the schedule was already stopped and its last run has ended
			var e *APIError
			if isNotFound(err) || (errors.As(err, &e) && e.Status == http.StatusConflict) {
				return nil
			}
			return err
		},
	}
}
