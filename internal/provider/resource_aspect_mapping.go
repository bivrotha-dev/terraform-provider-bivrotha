package provider

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// Aspect mappings (docs/concepts/aspects.md, "Mapping your own fields"): which standard aspect a field of
// the org's events is, over /api/v1/aspects/mappings. A mapping is named by event, source path and aspect.

// aspectMappingID joins the three names; the aspect never holds a "|", so the first and the last one split it.
func aspectMappingID(v vals) string {
	return sv(v, "event") + "|" + sv(v, "sourcePath") + "|" + sv(v, "aspect")
}

func aspectMappingFromID(id string) vals {
	first, last := strings.Index(id, "|"), strings.LastIndex(id, "|")
	if first < 0 || first == last {
		return vals{}
	}
	return vals{"event": id[:first], "sourcePath": id[first+1 : last], "aspect": id[last+1:]}
}

func newAspectMappingResource() resource.Resource {
	return &docResource{
		typ: "aspect_mapping",
		desc: "Which standard aspect a field of this org's events is, so the sender keeps its own field names. " +
			"The engine reads the value at source_path of the event named event (or of every event, *) as the aspect, " +
			"turns it through value_map and converts numbers from unit; the field stays on the event, and an aspect " +
			"the event sends itself wins. The whole mapping is replaced on each apply; changing event, source_path or " +
			"aspect recreates it. Destroy stops the mapping; values already on profiles stay.",
		fields: []field{
			{tf: "event", api: "event", required: true, replace: true, desc: "The event name the mapping applies to, or * for every event."},
			{tf: "source_path", api: "sourcePath", required: true, replace: true, desc: "JSON pointer of the field in the event's attributes, like /shipMode."},
			{tf: "aspect", api: "aspect", required: true, replace: true, desc: "The aspect key, e.g. marketplace_seller.fulfilment_method."},
			{tf: "value_map", api: "valueMap", kind: kJSON, desc: "JSON object (use jsonencode): your value to the aspect's enum value. Only for enum and multi_enum aspects; every target must be a value of the aspect."},
			{tf: "unit", api: "unit", desc: "The unit of your numbers (inch, lb, currency_minor, percent, fahrenheit, ...); the engine converts them to the aspect's unit."},
			{tf: "updated_at", api: "updatedAt", computed: true, desc: "When the mapping last changed."},
		},
		id:     aspectMappingID,
		fromID: aspectMappingFromID,
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var page struct {
				Items []vals `json:"items"`
			}
			q := url.Values{"event": {sv(v, "event")}, "aspect": {sv(v, "aspect")}, "limit": {"100"}}
			if _, err := c.send(ctx, http.MethodGet, "aspects/mappings", q, nil, &page, ""); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			for _, row := range page.Items {
				if sv(row, "event") == sv(v, "event") && sv(row, "sourcePath") == sv(v, "sourcePath") {
					// the API names the aspect by its current key; the config may use a retired alias
					row["aspect"] = sv(v, "aspect")
					return row, nil
				}
			}
			return nil, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			var row vals
			body := vals{"event": v["event"], "sourcePath": v["sourcePath"], "aspect": v["aspect"], "valueMap": v["valueMap"], "unit": v["unit"]}
			if _, err := c.send(ctx, http.MethodPut, "aspects/mappings", nil, body, &row, ""); err != nil {
				return nil, err
			}
			row["aspect"] = sv(v, "aspect")
			return row, nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			q := url.Values{"event": {sv(v, "event")}, "sourcePath": {sv(v, "sourcePath")}, "aspect": {sv(v, "aspect")}}
			_, err := c.send(ctx, http.MethodDelete, "aspects/mappings", q, nil, nil, "")
			return err
		},
	}
}
