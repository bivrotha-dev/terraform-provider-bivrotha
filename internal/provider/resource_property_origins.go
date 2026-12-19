package provider

import (
	"context"
	"net/http"
	"net/url"
	"sort"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// liveOrigins is the set of origins the property declares now (GET /properties/{id}/origins), sorted.
func liveOrigins(ctx context.Context, c *Client, propertyID string) ([]string, error) {
	var doc struct {
		Origins []struct {
			Origin string `json:"origin"`
		} `json:"origins"`
	}
	if err := c.Do(ctx, http.MethodGet, "properties/"+url.PathEscape(propertyID)+"/origins", q("orgId", c.Org), nil, &doc); err != nil {
		return nil, err
	}
	out := []string{}
	for _, o := range doc.Origins {
		out = append(out, o.Origin)
	}
	sort.Strings(out)
	return out, nil
}

// setOrigins makes the property's declared origins exactly want: it adds what is missing and removes the rest.
func setOrigins(ctx context.Context, c *Client, propertyID string, want []string) error {
	have, err := liveOrigins(ctx, c, propertyID)
	if err != nil {
		return err
	}
	in := func(xs []string, x string) bool {
		for _, y := range xs {
			if y == x {
				return true
			}
		}
		return false
	}
	add, remove := []string{}, []string{}
	for _, w := range want {
		if !in(have, w) {
			add = append(add, w)
		}
	}
	for _, h := range have {
		if !in(want, h) {
			remove = append(remove, h)
		}
	}
	if len(add) == 0 && len(remove) == 0 {
		return nil
	}
	body := vals{"orgId": c.Org}
	if len(add) > 0 {
		body["add"] = add
	}
	if len(remove) > 0 {
		body["remove"] = remove
	}
	return c.Do(ctx, http.MethodPut, "properties/"+url.PathEscape(propertyID)+"/origins", nil, body, nil)
}

func newPropertyOriginsResource() resource.Resource {
	return &docResource{
		typ: "property_origins",
		desc: "The origins besides websites that may use a property's public key (F-P31): browser extensions " +
			"(chrome-extension://<id>), desktop webviews (tauri://localhost), the literal native (apps send no " +
			"Origin) and null (dev properties only). The list is the whole set; destroy removes them all. " +
			"A prod property needs the environment confirmed: set confirm_environment = \"prod\" on the provider.",
		fields: []field{
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property id."},
			{tf: "origins", api: "origins", kind: kStrings, required: true, desc: "Origins, in alphabetical order (the API returns them sorted). At most 50."},
		},
		id:     func(v vals) string { return sv(v, "propertyId") },
		fromID: func(id string) vals { return vals{"propertyId": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			have, err := liveOrigins(ctx, c, sv(v, "propertyId"))
			if err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			if len(have) == 0 {
				return nil, nil
			}
			xs := make([]any, len(have))
			for i, h := range have {
				xs[i] = h
			}
			return vals{"propertyId": sv(v, "propertyId"), "origins": xs}, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			return nil, setOrigins(ctx, c, sv(v, "propertyId"), stringList(v, "origins"))
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return setOrigins(ctx, c, sv(v, "propertyId"), []string{})
		},
	}
}
