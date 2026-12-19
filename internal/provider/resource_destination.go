package provider

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// POST/GET /destinations, PUT/PATCH(enabled)/DELETE /destinations/{id}.
type destinationResource struct{ base }

type destinationModel struct {
	ID        types.String `tfsdk:"id"`
	CatalogID types.String `tfsdk:"catalog_id"`
	Name      types.String `tfsdk:"name"`
	Config    types.Map    `tfsdk:"config"`
	Enabled   types.Bool   `tfsdk:"enabled"`
	// MaxAttempts and MaxAgeHours bound the retries of one delivery (defaults 33 and 24).
	MaxAttempts types.Int64 `tfsdk:"max_attempts"`
	MaxAgeHours types.Int64 `tfsdk:"max_age_hours"`
}

func newDestinationResource() resource.Resource { return &destinationResource{} }

func (r *destinationResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_destination"
}

func (r *destinationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A delivery destination from the integrations catalog.",
		Attributes: map[string]schema.Attribute{
			"id":         computedStr("Destination id."),
			"catalog_id": schema.StringAttribute{Required: true, Description: "Catalog entry id, e.g. `webhook`."},
			"name":       schema.StringAttribute{Required: true, Description: "Display name."},
			"config": schema.MapAttribute{Required: true, Sensitive: true, ElementType: types.StringType,
				Description: "Connector settings. The API only exposes per-key SHA-256 digests, so drift is detected by digest."},
			"enabled": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true), Description: "Whether delivery is on."},
			"max_attempts": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(33),
				Description: "Failed attempts before a delivery is dead-lettered (1 to 64). Waits grow from 10 s to 1 h, so the default spans about 24 h."},
			"max_age_hours": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(24),
				Description: "Hours a delivery is retried after it was queued (1 to 168)."},
		},
	}
}

// sameCatalogID is the catalog id to keep in state: the configured one when it is an alias of the
// canonical id the API answered (`x` for `crm.x`, `suite.x` for `envelope.x`), so
// Terraform does not see a different value than the one in the file; otherwise the canonical id.
func sameCatalogID(configured types.String, canonical types.String) types.String {
	c, id := strings.ToLower(strings.TrimSpace(configured.ValueString())), canonical.ValueString()
	_, bare, _ := strings.Cut(id, ".")
	if c != "" && (c == id || c == bare || (strings.HasPrefix(id, "envelope.") && c == "suite."+bare)) {
		return configured
	}
	return canonical
}

func sha(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }

func (m *destinationModel) fill(ctx context.Context, row map[string]any) {
	m.ID, m.Name = str(row, "id"), str(row, "name")
	m.CatalogID = sameCatalogID(m.CatalogID, str(row, "catalogId"))
	if e, ok := row["enabled"].(bool); ok {
		m.Enabled = types.BoolValue(e)
	}
	if n, ok := row["maxAttempts"].(float64); ok {
		m.MaxAttempts = types.Int64Value(int64(n))
	}
	if n, ok := row["maxAgeHours"].(float64); ok {
		m.MaxAgeHours = types.Int64Value(int64(n))
	}
	live, ok := row["config"].(map[string]any)
	if !ok {
		return
	}
	cur := map[string]string{}
	m.Config.ElementsAs(ctx, &cur, false)
	same := len(cur) == len(live)
	for k, v := range cur {
		same = same && fmt.Sprint(live[k]) == sha(v)
	}
	if !same { // surface drift: the digests can never equal the configured values
		digests := map[string]string{}
		for k, v := range live {
			digests[k] = fmt.Sprint(v)
		}
		m.Config, _ = types.MapValueFrom(ctx, types.StringType, digests)
	}
}

func (m *destinationModel) body(ctx context.Context) map[string]any {
	cfg := map[string]string{}
	m.Config.ElementsAs(ctx, &cfg, false)
	b := map[string]any{"catalogId": m.CatalogID.ValueString(), "name": m.Name.ValueString(), "config": cfg}
	if !m.MaxAttempts.IsNull() && !m.MaxAttempts.IsUnknown() {
		b["maxAttempts"] = m.MaxAttempts.ValueInt64()
	}
	if !m.MaxAgeHours.IsNull() && !m.MaxAgeHours.IsUnknown() {
		b["maxAgeHours"] = m.MaxAgeHours.ValueInt64()
	}
	return b
}

func (r *destinationResource) setEnabled(ctx context.Context, id string, on bool) (map[string]any, error) {
	var row map[string]any
	err := r.c.Do(ctx, http.MethodPatch, "destinations/"+id, nil, map[string]any{"enabled": on}, &row)
	return row, err
}

func (r *destinationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m destinationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var row map[string]any
	if err := r.c.Do(ctx, http.MethodPost, "destinations", nil, m.body(ctx), &row); err != nil {
		resp.Diagnostics.AddError("Create destination failed", err.Error())
		return
	}
	want := m.Enabled
	m.fill(ctx, row)
	if e, ok := row["enabled"].(bool); ok && e != want.ValueBool() {
		if _, err := r.setEnabled(ctx, m.ID.ValueString(), want.ValueBool()); err != nil {
			resp.Diagnostics.AddError("Set destination enabled failed", err.Error())
		}
	}
	m.Enabled = want
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *destinationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m destinationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	row, err := r.c.find(ctx, "destinations", "id", m.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read destination failed", err.Error())
		return
	}
	if row == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	m.fill(ctx, row)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *destinationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m, st destinationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := st.ID.ValueString()
	if err := r.c.Do(ctx, http.MethodPut, "destinations/"+id, nil, m.body(ctx), nil); err != nil {
		resp.Diagnostics.AddError("Update destination failed", err.Error())
		return
	}
	if !m.Enabled.Equal(st.Enabled) {
		if _, err := r.setEnabled(ctx, id, m.Enabled.ValueBool()); err != nil {
			resp.Diagnostics.AddError("Set destination enabled failed", err.Error())
			return
		}
	}
	m.ID = st.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *destinationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m destinationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if err := r.c.Do(ctx, http.MethodDelete, "destinations/"+m.ID.ValueString(), nil, nil, nil); err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Delete destination failed", err.Error())
	}
}

func (r *destinationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
