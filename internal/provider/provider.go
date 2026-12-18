package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"reflect"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type bivrothaProvider struct{ version string }

type providerModel struct {
	BaseURL  types.String `tfsdk:"base_url"`
	Token    types.String `tfsdk:"token"`
	Org      types.String `tfsdk:"org"`
	Confirm  types.String `tfsdk:"confirm_environment"`
	Approval types.String `tfsdk:"config_approval"`
}

func New(version string) func() provider.Provider {
	return func() provider.Provider { return &bivrothaProvider{version: version} }
}

func (p *bivrothaProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "bivrotha"
	resp.Version = p.version
}

func (p *bivrothaProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages Bivrotha workspace configuration through the management API (the same resources `net apply` manages).",
		Attributes: map[string]schema.Attribute{
			"base_url": schema.StringAttribute{Optional: true, Description: "Bivrotha app URL, e.g. https://app.bivrotha.com. Env: NET_API_URL."},
			"token":    schema.StringAttribute{Optional: true, Sensitive: true, Description: "API session token sent as `Authorization: Bearer`. Env: NET_API_TOKEN."},
			"org":      schema.StringAttribute{Optional: true, Description: "Organization id (UUID) all resources are scoped to. Env: NET_ORG."},

			"confirm_environment": schema.StringAttribute{Optional: true, Description: "Set to \"prod\" to allow flag writes to prod properties (sent as x-confirm-environment). Env: BIVROTHA_CONFIRM_ENV."},
			"config_approval":     schema.StringAttribute{Optional: true, Description: "Id of an approved config request (POST /config/approvals) covering this apply; sent as x-config-approval. Needed for sensitive kinds when the org requires four eyes. Env: BIVROTHA_CONFIG_APPROVAL."},
		},
	}
}

func pick(v types.String, env string) string {
	if !v.IsNull() && !v.IsUnknown() && v.ValueString() != "" {
		return v.ValueString()
	}
	return os.Getenv(env)
}

func (p *bivrothaProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var m providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	c := &Client{
		BaseURL: pick(m.BaseURL, "NET_API_URL"),
		Token:   pick(m.Token, "NET_API_TOKEN"),
		Org:     pick(m.Org, "NET_ORG"),
		HTTP:    &http.Client{Timeout: 60 * time.Second},

		ConfirmEnv: pick(m.Confirm, "BIVROTHA_CONFIRM_ENV"),
		Approval:   pick(m.Approval, "BIVROTHA_CONFIG_APPROVAL"),
	}
	if c.BaseURL == "" {
		resp.Diagnostics.AddAttributeError(path.Root("base_url"), "Missing base_url", "Set base_url or NET_API_URL.")
	}
	if c.Token == "" {
		resp.Diagnostics.AddAttributeError(path.Root("token"), "Missing token", "Set token or NET_API_TOKEN.")
	}
	if c.Org == "" {
		resp.Diagnostics.AddAttributeError(path.Root("org"), "Missing org", "Set org or NET_ORG.")
	}
	resp.ResourceData = c
	resp.DataSourceData = c
}

func (p *bivrothaProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		newPropertyResource, newSourceResource, newDestinationResource,
		newAudienceResource, newSchemaResource, newTransformationResource,
		// config as code (CFG-1, CFG-6)
		newFlagResource, newPredictionResource, newJourneyResource, newIdentityRulesResource,
		newHandoffResource, newWarehouseModelResource, newMemberResource, newConnectorSourceResource,
		newExperimentResource, newCatalogResource, newWarehouseConnectionResource,
		newConsentSettingsResource, newSdkConfigResource, newEventPolicyResource,
	}
}

func (p *bivrothaProvider) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{newPropertyDataSource, newSchemaDataSource}
}

// base carries the configured client into every resource and data source.
type base struct{ c *Client }

func (b *base) setClient(data any, diags interface{ AddError(string, string) }) {
	if data == nil {
		return
	}
	c, ok := data.(*Client)
	if !ok {
		diags.AddError("Unexpected provider data", fmt.Sprintf("got %T", data))
		return
	}
	b.c = c
}

func (b *base) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	b.setClient(req.ProviderData, &resp.Diagnostics)
}

// --- value helpers ---

func str(m map[string]any, k string) types.String {
	v, ok := m[k]
	if !ok || v == nil {
		return types.StringNull()
	}
	return types.StringValue(fmt.Sprint(v))
}

func optStr(v types.String) *string {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	s := v.ValueString()
	return &s
}

// jsonValue renders live as a JSON string, keeping the prior string when it is semantically equal (no whitespace/key-order drift).
func jsonValue(prior types.String, live any) types.String {
	if !prior.IsNull() && !prior.IsUnknown() {
		var p any
		if json.Unmarshal([]byte(prior.ValueString()), &p) == nil && reflect.DeepEqual(p, normalize(live)) {
			return prior
		}
	}
	b, _ := json.Marshal(live)
	return types.StringValue(string(b))
}

func normalize(v any) any {
	b, _ := json.Marshal(v)
	var out any
	_ = json.Unmarshal(b, &out)
	return out
}

func parseJSONObject(s types.String) (map[string]any, error) {
	if s.IsNull() || s.IsUnknown() || s.ValueString() == "" {
		return map[string]any{}, nil
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(s.ValueString()), &m); err != nil {
		return nil, fmt.Errorf("must be a JSON object: %w", err)
	}
	return m, nil
}

func stringList(m map[string]any, k string) []string {
	out := []string{}
	if xs, ok := m[k].([]any); ok {
		for _, x := range xs {
			out = append(out, fmt.Sprint(x))
		}
	}
	return out
}
