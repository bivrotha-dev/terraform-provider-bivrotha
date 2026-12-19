package provider

import (
	"context"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// writeProofSettings is what a property has now (GET /properties/{id}): write_proof and pixel_without_origin.
func writeProofSettings(ctx context.Context, c *Client, propertyID string) (vals, error) {
	var doc map[string]any
	if err := c.Do(ctx, http.MethodGet, "properties/"+url.PathEscape(propertyID), q("orgId", c.Org), nil, &doc); err != nil {
		return nil, err
	}
	mode, _ := doc["writeProof"].(string)
	if mode == "" {
		mode = "origin"
	}
	pixel, _ := doc["pixelWithoutOrigin"].(bool)
	return vals{"propertyId": propertyID, "writeProof": mode, "pixelWithoutOrigin": pixel}, nil
}

// setWriteProof PATCHes both settings, so the resource is the whole of them.
func setWriteProof(ctx context.Context, c *Client, propertyID, mode string, pixel bool) error {
	body := vals{"orgId": c.Org, "writeProof": mode, "pixelWithoutOrigin": pixel}
	return c.Do(ctx, http.MethodPatch, "properties/"+url.PathEscape(propertyID), nil, body, nil)
}

func newPropertyWriteProofResource() resource.Resource {
	return &docResource{
		typ: "property_write_proof",
		desc: "What a property's public-key writes must prove (EV-23) and whether the image pixel accepts a " +
			"request with no origin (EV-109). write_proof is origin (the Origin must be an allowed domain), " +
			"monitor (as origin; writes that would fail under visitor_token are accepted with a warning and " +
			"counted) or visitor_token (every write needs an X-Bivrotha-Visitor token your server minted, so " +
			"native apps with no Origin can write). Destroy goes back to origin and false.",
		fields: []field{
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property id."},
			{tf: "write_proof", api: "writeProof", def: "origin", desc: "origin, monitor or visitor_token. visitor_token needs visitor tokens enabled on the edge (a write that answers 501 not_configured means they are not)."},
			{tf: "pixel_without_origin", api: "pixelWithoutOrigin", kind: kBool, def: false, desc: "Accept GET /v1/pixel with neither Origin nor Referer (an <img> in an email)."},
		},
		id:     func(v vals) string { return sv(v, "propertyId") },
		fromID: func(id string) vals { return vals{"propertyId": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			live, err := writeProofSettings(ctx, c, sv(v, "propertyId"))
			if err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			return live, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			pixel, _ := v["pixelWithoutOrigin"].(bool)
			return nil, setWriteProof(ctx, c, sv(v, "propertyId"), sv(v, "writeProof"), pixel)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return setWriteProof(ctx, c, sv(v, "propertyId"), "origin", false)
		},
	}
}
