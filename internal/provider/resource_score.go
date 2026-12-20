package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newScoreResource() resource.Resource {
	return &docResource{
		typ:  "score",
		desc: "A score defined by a formula (MK-23): weighted terms over a trait, a computed trait, an audience or another score, each turned into 0..1; the score is the weighted mean and its band the first band it is below. The name is shared with predictions.",
		fields: []field{
			{tf: "name", api: "name", required: true, replace: true, desc: "Score name (^[A-Za-z0-9_]{1,64}$)."},
			{tf: "terms", api: "terms", kind: kJSON, required: true, desc: "JSON list of terms (use jsonencode), at most 20: {id, weight, input = {type = \"trait\"|\"computed\"|\"audience\"|\"prediction\", ...}, transform = {type = \"linear\"|\"step\"|\"present\", ...}, invert, missing}."},
			{tf: "bands", api: "bands", kind: kJSON, required: true, desc: "JSON list of 2 to 7 bands in ascending order: {name, below}; the last band has no below."},
			{tf: "aspect", api: "aspect", desc: "An enum aspect the band fills as a derived value, such as account.account_health."},
			{tf: "band_values", api: "bandValues", kind: kJSON, desc: "JSON map of band name to the aspect value it fills (use jsonencode)."},
			{tf: "purpose", api: "purpose", def: "analytics", desc: "The purpose the score serves."},
		},
		id:     func(v vals) string { return sv(v, "name") },
		fromID: func(id string) vals { return vals{"name": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			return c.findIn(ctx, "scores", nil, "name", sv(v, "name"))
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			return nil, c.Do(ctx, http.MethodPut, "scores/"+url.PathEscape(sv(v, "name")), nil, without(v, "name"), nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "scores/"+url.PathEscape(sv(v, "name")), nil, nil, nil)
		},
	}
}
