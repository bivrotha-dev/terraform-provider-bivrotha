package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newSdkConfigResource() resource.Resource {
	return &docResource{
		typ:  "sdk_config",
		desc: "The SDK remote config document of one property (WEB-14). Prod properties need provider confirm_environment = \"prod\". Destroy saves an empty document (SDK defaults).",
		fields: []field{
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property id."},
			{tf: "config", api: "config", kind: kJSON, required: true, desc: "The document as JSON (enabled, sampling, allowEvents, autocapture, ...; use jsonencode)."},
		},
		id:     func(v vals) string { return sv(v, "propertyId") },
		fromID: func(id string) vals { return vals{"propertyId": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r struct {
				Config    map[string]any `json:"config"`
				UpdatedAt *string        `json:"updatedAt"`
			}
			pid := sv(v, "propertyId")
			if err := c.Do(ctx, http.MethodGet, "sdk-config", q("propertyId", pid), nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			if r.UpdatedAt == nil {
				return nil, nil
			}
			return vals{"propertyId": pid, "config": r.Config}, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			return nil, c.Do(ctx, http.MethodPut, "sdk-config", q("propertyId", sv(v, "propertyId")), v["config"], nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodPut, "sdk-config", q("propertyId", sv(v, "propertyId")), vals{}, nil)
		},
	}
}
