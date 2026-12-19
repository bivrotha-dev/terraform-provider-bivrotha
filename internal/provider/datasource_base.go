package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

type dsBase struct{ c *Client }

func (b *dsBase) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	var x base
	x.setClient(req.ProviderData, &resp.Diagnostics)
	b.c = x.c
}
