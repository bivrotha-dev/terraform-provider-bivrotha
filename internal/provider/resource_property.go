package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// POST/GET /api/v1/properties, PUT/DELETE /api/v1/properties/{id}. Delete is refused (409) while live API keys point at it.
type propertyResource struct{ base }

type propertyModel struct {
	ID        types.String `tfsdk:"id"`
	OrgID     types.String `tfsdk:"org_id"`
	NicheNode types.String `tfsdk:"niche_node"`
	// SecondaryNicheNode is a second niche for a property that spans two.
	SecondaryNicheNode types.String `tfsdk:"secondary_niche_node"`
	SharingMode        types.String `tfsdk:"sharing_mode"`
	Environment        types.String `tfsdk:"environment"`
	PublicKey          types.String `tfsdk:"public_key"`
	Domains            types.List   `tfsdk:"domains"`
	CreatedAt          types.String `tfsdk:"created_at"`
	// DashboardURL (OP-33): where the property is in the dashboard.
	DashboardURL types.String `tfsdk:"dashboard_url"`
	// TrustedProxies (ID-8): egress IPs/CIDRs of the customer's own first-party proxy.
	TrustedProxies types.List `tfsdk:"trusted_proxies"`
	// TestMode (EDGE-5, DX-7): every call to the property, its public key included, is a test call.
	TestMode types.Bool `tfsdk:"test_mode"`
	// Timezone (EV-30): IANA zone that defines the property's day.
	Timezone types.String `tfsdk:"timezone"`
	// GuestRetentionDays (PF-21): days an anonymous profile of the property is kept; null follows the org default.
	GuestRetentionDays types.Int64 `tfsdk:"guest_retention_days"`
	// InterestAttributes (PF-37): JSON list of the event attributes that become the property's private interests; null follows the org's list.
	InterestAttributes types.String `tfsdk:"interest_attributes"`
}

func newPropertyResource() resource.Resource { return &propertyResource{} }

func (r *propertyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_property"
}

func computedStr(desc string) schema.StringAttribute {
	return schema.StringAttribute{Computed: true, Description: desc,
		PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}
}

func replaceStr() []planmodifier.String {
	return []planmodifier.String{stringplanmodifier.RequiresReplace()}
}

func (r *propertyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A property (site or app). niche_node, sharing_mode, environment, timezone and test_mode update in place. Destroy fails while unrevoked API keys still point at the property.",
		Attributes: map[string]schema.Attribute{
			"id":                   computedStr("Property id."),
			"org_id":               computedStr("Owning organization (the provider's org)."),
			"niche_node":           schema.StringAttribute{Optional: true, Description: "Taxonomy node id (GET /api/v1/network/taxonomy), e.g. commerce.fashion."},
			"secondary_niche_node": schema.StringAttribute{Optional: true, Description: "A second taxonomy node for a property that spans two niches; network block lists match a property by either niche."},
			"sharing_mode":         schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("private"), Description: "private (nothing leaves the org), network (consenting visitors' interests cross) or collab (network plus approved clean rooms). See /docs/network."},
			"environment":          schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("prod"), Description: "dev, staging or prod."},
			"public_key":           computedStr("Public key."),
			"domains": schema.ListAttribute{Computed: true, ElementType: types.StringType, Description: "Verified domains.",
				PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()}},
			"created_at": computedStr("Creation time."),
			"test_mode": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false),
				Description: "Test mode: every call to this property, its public key included, is a test call. The edge " +
					"validates and answers as usual but keeps test events out of profiles, audiences, destinations, " +
					"billing and the network. See /docs/guides/test-mode."},
			"timezone": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("UTC"),
				Description: "IANA time zone (for example America/Los_Angeles) that defines the property's day: daily event budgets reset at its local midnight and analytics days start there. Billing months and quotas stay UTC."},
			"dashboard_url": dashboardURLAttr(),
			"trusted_proxies": schema.ListAttribute{Optional: true, Computed: true,
				ElementType: types.StringType,
				Description: "Egress IPs or CIDRs of your own first-party proxy (up to 20); the edge " +
					"reads the visitor's address from its X-Forwarded-For.",
				PlanModifiers: []planmodifier.List{listplanmodifier.UseStateForUnknown()}},
			"guest_retention_days": schema.Int64Attribute{Optional: true,
				Description: "Days an anonymous (guest) profile of this property is kept after its last event, 1 to 395. " +
					"Above 30 only while the visitor's consent receipt is live; cannot exceed the organization's event " +
					"retention. Omit it to follow the organization default (30)."},
			"interest_attributes": schema.StringAttribute{Optional: true,
				Description: "JSON list of the event attributes that become this property's private interests, " +
					"[{\"attribute\": \"era\"}, {\"attribute\": \"price\", \"bands\": [25, 75]}] (at most 12; use jsonencode). " +
					"Omit it to follow the organization's list (bivrotha_interest_settings; default category and brand). " +
					"`size` and sensitive terms are refused."},
		},
	}
}

func (m *propertyModel) fill(ctx context.Context, row map[string]any) {
	m.ID, m.OrgID, m.PublicKey, m.CreatedAt = str(row, "id"), str(row, "orgId"), str(row, "publicKey"), str(row, "createdAt")
	m.NicheNode, m.SharingMode, m.Environment = str(row, "nicheNode"), str(row, "sharingMode"), str(row, "environment")
	m.SecondaryNicheNode = str(row, "secondaryNicheNode")
	m.Timezone = str(row, "timezone")
	m.DashboardURL = dashboardURL(m.DashboardURL, row)
	m.Domains, _ = types.ListValueFrom(ctx, types.StringType, stringList(row, "domains"))
	m.TrustedProxies, _ = types.ListValueFrom(ctx, types.StringType, stringList(row, "trustedProxies"))
	test, _ := row["testMode"].(bool)
	m.TestMode = types.BoolValue(test)
	m.GuestRetentionDays = types.Int64Null()
	if d, ok := row["guestRetentionDays"].(float64); ok {
		m.GuestRetentionDays = types.Int64Value(int64(d))
	}
	m.fillInterestAttributes(row)
}

// fillInterestAttributes reads the property's own list back: null while it inherits the org's, and the
// configured text when it means the same list (so formatting never shows as a change).
func (m *propertyModel) fillInterestAttributes(row map[string]any) {
	if _, listed := row["interestAttributesInherited"]; !listed {
		return // a list row carries no interest attributes: keep what the plan or state holds
	}
	if inherited, _ := row["interestAttributesInherited"].(bool); inherited || row["interestAttributes"] == nil {
		m.InterestAttributes = types.StringNull()
		return
	}
	if !m.InterestAttributes.IsNull() && !m.InterestAttributes.IsUnknown() {
		var prior any
		if json.Unmarshal([]byte(m.InterestAttributes.ValueString()), &prior) == nil && reflect.DeepEqual(prior, row["interestAttributes"]) {
			return
		}
	}
	b, _ := json.Marshal(row["interestAttributes"])
	m.InterestAttributes = types.StringValue(string(b))
}

// interestAttributes adds the list to a write body: the parsed JSON, or null (follow the org) when unset.
func (m *propertyModel) interestAttributes(body map[string]any) error {
	body["interestAttributes"] = nil
	if m.InterestAttributes.IsNull() || m.InterestAttributes.IsUnknown() {
		return nil
	}
	var list []any
	if err := json.Unmarshal([]byte(m.InterestAttributes.ValueString()), &list); err != nil {
		return err
	}
	body["interestAttributes"] = list
	return nil
}

// proxies adds trusted_proxies to a write body when the plan sets it.
func (m *propertyModel) proxies(ctx context.Context, body map[string]any) {
	if m.TrustedProxies.IsNull() || m.TrustedProxies.IsUnknown() {
		return
	}
	var xs []string
	m.TrustedProxies.ElementsAs(ctx, &xs, false)
	body["trustedProxies"] = append([]string{}, xs...)
}

// zone adds timezone to a write body when the plan sets it.
func (m *propertyModel) zone(body map[string]any) {
	if v := optStr(m.Timezone); v != nil {
		body["timezone"] = *v
	}
}

func (r *propertyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m propertyModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := map[string]any{"orgId": r.c.Org, "sharingMode": m.SharingMode.ValueString(), "environment": m.Environment.ValueString()}
	if v := optStr(m.NicheNode); v != nil {
		body["nicheNode"] = *v
	}
	if v := optStr(m.SecondaryNicheNode); v != nil {
		body["secondaryNicheNode"] = *v
	}
	m.proxies(ctx, body)
	body["testMode"] = m.TestMode.ValueBool()
	m.zone(body)
	var row map[string]any
	if err := r.c.Do(ctx, http.MethodPost, "properties", nil, body, &row); err != nil {
		resp.Diagnostics.AddError("Create property failed", err.Error())
		return
	}
	// the create body does not take it: guest retention is set by an update
	if !m.GuestRetentionDays.IsNull() && !m.GuestRetentionDays.IsUnknown() {
		put := map[string]any{"guestRetentionDays": m.GuestRetentionDays.ValueInt64()}
		if err := r.c.Do(ctx, http.MethodPut, "properties/"+str(row, "id").ValueString(), nil, put, &row); err != nil {
			resp.Diagnostics.AddError("Set guest retention failed", err.Error())
			return
		}
	}
	// the create body does not take the interest attributes either
	if !m.InterestAttributes.IsNull() && !m.InterestAttributes.IsUnknown() {
		put := map[string]any{}
		if err := m.interestAttributes(put); err != nil {
			resp.Diagnostics.AddError("interest_attributes must be a JSON list", err.Error())
			return
		}
		if err := r.c.Do(ctx, http.MethodPut, "properties/"+str(row, "id").ValueString(), nil, put, &row); err != nil {
			resp.Diagnostics.AddError("Set interest attributes failed", err.Error())
			return
		}
	}
	m.fill(ctx, row)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	if !resp.Diagnostics.HasError() {
		r.markOne(ctx, &resp.Diagnostics, "properties", m.ID.ValueString(), m.ID.ValueString())
	}
}

func (r *propertyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m propertyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	row, err := r.c.find(ctx, "properties", "id", m.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read property failed", err.Error())
		return
	}
	if row == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	// the list row has no interest attributes: the item route carries the property's list (PF-37)
	var one map[string]any
	if err := r.c.Do(ctx, http.MethodGet, "properties/"+m.ID.ValueString(), nil, nil, &one); err == nil {
		row["interestAttributes"], row["interestAttributesInherited"] = one["interestAttributes"], one["interestAttributesInherited"]
	}
	m.fill(ctx, row)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *propertyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m, st propertyModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// null clears the niche node; omitted fields are left alone by the API.
	body := map[string]any{"sharingMode": m.SharingMode.ValueString(), "environment": m.Environment.ValueString(), "nicheNode": nil, "secondaryNicheNode": nil}
	if v := optStr(m.NicheNode); v != nil {
		body["nicheNode"] = *v
	}
	if v := optStr(m.SecondaryNicheNode); v != nil {
		body["secondaryNicheNode"] = *v
	}
	m.proxies(ctx, body)
	body["testMode"] = m.TestMode.ValueBool()
	m.zone(body)
	// null clears it back to the org default
	body["guestRetentionDays"] = nil
	if !m.GuestRetentionDays.IsNull() && !m.GuestRetentionDays.IsUnknown() {
		body["guestRetentionDays"] = m.GuestRetentionDays.ValueInt64()
	}
	// null follows the org's list again
	if err := m.interestAttributes(body); err != nil {
		resp.Diagnostics.AddError("interest_attributes must be a JSON list", err.Error())
		return
	}
	var row map[string]any
	if err := r.c.Do(ctx, http.MethodPut, "properties/"+st.ID.ValueString(), nil, body, &row); err != nil {
		resp.Diagnostics.AddError("Update property failed", err.Error())
		return
	}
	m.fill(ctx, row)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	if !resp.Diagnostics.HasError() {
		r.markOne(ctx, &resp.Diagnostics, "properties", m.ID.ValueString(), m.ID.ValueString())
	}
}

func (r *propertyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m propertyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.c.Do(ctx, http.MethodDelete, "properties/"+m.ID.ValueString(), nil, nil, nil); err != nil {
		resp.Diagnostics.AddError("Delete property failed", err.Error()+" (revoke its API keys first if this is 409 property_has_active_keys)")
	}
	if !resp.Diagnostics.HasError() {
		r.releaseOne(ctx, &resp.Diagnostics, "properties", m.ID.ValueString())
	}
}

func (r *propertyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
