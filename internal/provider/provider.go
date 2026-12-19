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
	Approve  types.String `tfsdk:"approval_id"`
	Approval types.String `tfsdk:"config_approval"` // alias of approval_id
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
		Description: "Manages Bivrotha workspace configuration through the management API (the same resources `bivrotha apply` manages).",
		Attributes: map[string]schema.Attribute{
			"base_url": schema.StringAttribute{Optional: true, Description: "Bivrotha app URL, e.g. https://app.bivrotha.com. Env: BIVROTHA_API_URL (NET_API_URL is a deprecated alias)."},
			"token":    schema.StringAttribute{Optional: true, Sensitive: true, Description: "API session token sent as `Authorization: Bearer`. Env: BIVROTHA_TOKEN (BIVROTHA_API_TOKEN, NET_API_TOKEN: deprecated aliases)."},
			"org":      schema.StringAttribute{Optional: true, Description: "Organization id (UUID) all resources are scoped to. Env: BIVROTHA_ORG (NET_ORG is a deprecated alias)."},

			"confirm_environment": schema.StringAttribute{Optional: true, Description: "Set to \"prod\" to allow flag writes to prod properties (sent as x-confirm-environment). Env: BIVROTHA_CONFIRM_ENV."},
			"approval_id":         schema.StringAttribute{Optional: true, Description: "Id of an approved config approval (`bivrotha approval request`), sent as x-config-approval so writes to sensitive kinds pass an approval policy. Env: BIVROTHA_CONFIG_APPROVAL."},
			"config_approval":     schema.StringAttribute{Optional: true, Description: "Alias of approval_id, used when approval_id is unset."},
		},
	}
}

// pick returns the configured value, else the first env var set (new BIVROTHA_* names before
// the deprecated NET_* ones).
func pick(v types.String, envs ...string) string {
	if !v.IsNull() && !v.IsUnknown() && v.ValueString() != "" {
		return v.ValueString()
	}
	for _, e := range envs {
		if x := os.Getenv(e); x != "" {
			return x
		}
	}
	return ""
}

func (p *bivrothaProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var m providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	c := &Client{
		BaseURL: pick(m.BaseURL, "BIVROTHA_API_URL", "NET_API_URL"),
		Token:   pick(m.Token, "BIVROTHA_TOKEN", "BIVROTHA_API_TOKEN", "NET_API_TOKEN"),
		Org:     pick(m.Org, "BIVROTHA_ORG", "NET_ORG"),
		HTTP:    &http.Client{Timeout: 60 * time.Second},

		ConfirmEnv: pick(m.Confirm, "BIVROTHA_CONFIRM_ENV"),
		ApprovalID: pick(m.Approve, "BIVROTHA_CONFIG_APPROVAL"),
	}
	if c.ApprovalID == "" {
		c.ApprovalID = m.Approval.ValueString()
	}
	if c.BaseURL == "" {
		resp.Diagnostics.AddAttributeError(path.Root("base_url"), "Missing base_url", "Set base_url or BIVROTHA_API_URL.")
	}
	if c.Token == "" {
		resp.Diagnostics.AddAttributeError(path.Root("token"), "Missing token", "Set token or BIVROTHA_TOKEN.")
	}
	if c.Org == "" {
		resp.Diagnostics.AddAttributeError(path.Root("org"), "Missing org", "Set org or BIVROTHA_ORG.")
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
		newRecommendationSlotResource, newCatalogFeedResource, newComputedTraitResource,
		newWarehouseExportResource, newPreferenceDefinitionResource,
		newSchemaSettingsResource, newMemberPolicyResource, newPreferenceCentreResource,
		// lookalikes (docs/lookalikes.md)
		newLookalikeConfigResource, newLookalikeSeedResource, newAspectOverrideResource,
	}
}

func (p *bivrothaProvider) DataSources(context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		newPropertyDataSource, newSchemaDataSource,
		// list data sources over the management API (CFG-6)
		listDS("properties", "properties", "All properties of the org."),
		listDS("audiences", "audiences", "All audiences."),
		listDS("destinations", "destinations", "All destinations."),
		listDS("sources", "sources", "All sources."),
		listDS("catalogs", "catalogs", "All recommendation catalogs."),
		listDS("recommendation_slots", "catalogs/slots", "All recommendation slots."),
		listDS("computed_traits", "computed-traits", "All computed traits."),
		listDS("warehouse_connections", "warehouse/connections", "All warehouse connections (no secrets)."),
		listDS("consent_purposes", "consent/purposes", "The consent purpose vocabulary.", "purposes"),
	}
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
