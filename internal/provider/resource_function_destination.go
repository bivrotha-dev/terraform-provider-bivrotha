package provider

import (
	"context"
	"net/http"
	"sort"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// A destination of catalog entry custom.function (IN-96): the request is built by your JavaScript in the
// engine sandbox. A secret in what it returns is `{{ secret.<name> }}`; the value goes in `config`.
type functionDestinationResource struct{ base }

type functionDestinationModel struct {
	ID             types.String `tfsdk:"id"`
	Name           types.String `tfsdk:"name"`
	Config         types.Map    `tfsdk:"config"`
	Enabled        types.Bool   `tfsdk:"enabled"`
	Source         types.String `tfsdk:"source"`
	AllowedHosts   types.Set    `tfsdk:"allowed_hosts"`
	ConsentPurpose types.String `tfsdk:"consent_purpose"`
	Transformation types.String `tfsdk:"transformation"`
	EventNames     types.Map    `tfsdk:"event_names"`
	Events         types.Set    `tfsdk:"events"`
}

func newFunctionDestinationResource() resource.Resource { return &functionDestinationResource{} }

func (r *functionDestinationResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_function_destination"
}

func (r *functionDestinationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A destination whose request is built by your JavaScript (catalog entry `custom.function`).",
		Attributes: map[string]schema.Attribute{
			"id":   computedStr("Destination id."),
			"name": schema.StringAttribute{Required: true, Description: "Display name."},
			"config": schema.MapAttribute{Optional: true, Sensitive: true, ElementType: types.StringType,
				Description: "Secrets by name (letters, digits, `_`), written `{{ secret.<name> }}` in what the function returns; keys starting `public_` are also passed to the function as `config`. Sealed; the API returns no values."},
			"enabled": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true), Description: "Whether delivery is on."},
			"source": schema.StringAttribute{Required: true,
				Description: "JavaScript defining `function request(event, config)` that returns `{method, url, headers?, body?}` or `null` to send nothing. At most 64 KiB; runs in a sandbox with no network, 20 ms and 4 MiB per call."},
			"allowed_hosts": schema.SetAttribute{Required: true, ElementType: types.StringType,
				Description: "Exact lower-case hosts (1 to 5) the request may go to, over https on the default port; redirects are not followed."},
			"consent_purpose": schema.StringAttribute{Required: true, Description: "The purpose a person must have granted."},
			"transformation": schema.StringAttribute{Optional: true,
				Description: "Name of a `bivrotha_transformation` with scope `destination`, run on each event before the function."},
			"event_names": schema.MapAttribute{Optional: true, ElementType: types.StringType,
				Description: "Event name -> the name the function receives."},
			"events": schema.SetAttribute{Optional: true, ElementType: types.StringType,
				Description: "Event names to send (a trailing `*` is a prefix); unset = every event."},
		},
	}
}

func (m *functionDestinationModel) body(ctx context.Context) map[string]any {
	cfg := map[string]string{}
	m.Config.ElementsAs(ctx, &cfg, false)
	var hosts []string
	m.AllowedHosts.ElementsAs(ctx, &hosts, false)
	sort.Strings(hosts)
	b := map[string]any{
		"catalogId": "custom.function", "name": m.Name.ValueString(), "config": cfg,
		"consentPurpose": m.ConsentPurpose.ValueString(),
		"function":       map[string]any{"source": m.Source.ValueString(), "allowedHosts": hosts},
		// sent empty when unset so a removed transformation is removed
		"transformation": m.Transformation.ValueString(),
	}
	if names := map[string]string{}; !m.EventNames.IsNull() {
		m.EventNames.ElementsAs(ctx, &names, false)
		b["eventNames"] = names
	}
	var events []string
	m.Events.ElementsAs(ctx, &events, false)
	if len(events) > 0 {
		sort.Strings(events)
		b["events"] = events
	}
	return b
}

func (m *functionDestinationModel) fill(ctx context.Context, row map[string]any) {
	m.ID, m.Name = str(row, "id"), str(row, "name")
	if e, ok := row["enabled"].(bool); ok {
		m.Enabled = types.BoolValue(e)
	}
	if p, ok := row["consentPurpose"].(string); ok && p != "" {
		m.ConsentPurpose = types.StringValue(p)
	}
	if t, ok := row["transformation"].(string); ok && t != "" {
		m.Transformation = types.StringValue(t)
	} else {
		m.Transformation = types.StringNull()
	}
	if f, ok := row["function"].(map[string]any); ok {
		if s, ok := f["source"].(string); ok {
			m.Source = types.StringValue(s)
		}
		if h, ok := f["allowedHosts"].([]any); ok {
			hosts := make([]string, 0, len(h))
			for _, v := range h {
				if s, ok := v.(string); ok {
					hosts = append(hosts, s)
				}
			}
			m.AllowedHosts, _ = types.SetValueFrom(ctx, types.StringType, hosts)
		}
	}
}

func (r *functionDestinationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m functionDestinationModel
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
		if err := r.c.Do(ctx, http.MethodPatch, "destinations/"+m.ID.ValueString(), nil, map[string]any{"enabled": want.ValueBool()}, nil); err != nil {
			resp.Diagnostics.AddError("Set destination enabled failed", err.Error())
		}
	}
	m.Enabled = want
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *functionDestinationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m functionDestinationModel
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

func (r *functionDestinationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m, st functionDestinationModel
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
		if err := r.c.Do(ctx, http.MethodPatch, "destinations/"+id, nil, map[string]any{"enabled": m.Enabled.ValueBool()}, nil); err != nil {
			resp.Diagnostics.AddError("Set destination enabled failed", err.Error())
			return
		}
	}
	m.ID = st.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *functionDestinationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m functionDestinationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if err := r.c.Do(ctx, http.MethodDelete, "destinations/"+m.ID.ValueString(), nil, nil, nil); err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Delete destination failed", err.Error())
	}
}

func (r *functionDestinationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
