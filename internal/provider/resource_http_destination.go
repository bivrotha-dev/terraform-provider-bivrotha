package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// A destination of catalog entry http.template (IN-38): POST/GET /destinations, PUT/PATCH(enabled)/DELETE /destinations/{id}.
// The request lives in `template`, a JSON object; a credential in it is `{{ secret.<name> }}` and the
// value goes in `config`, which is sealed and never read back.
type httpDestinationResource struct{ base }

type httpDestinationModel struct {
	ID       types.String `tfsdk:"id"`
	Name     types.String `tfsdk:"name"`
	Config   types.Map    `tfsdk:"config"`
	Enabled  types.Bool   `tfsdk:"enabled"`
	Template types.String `tfsdk:"template"`
	Events   types.Set    `tfsdk:"events"`
	// FieldMap: attribute -> a source path, or a rule as a JSON object text (IN-24).
	FieldMap     types.Map    `tfsdk:"field_map"`
	PropertyIDs  types.Set    `tfsdk:"property_ids"`
	Environments types.Set    `tfsdk:"environments"`
	Filter       types.String `tfsdk:"filter"`
}

func newHTTPDestinationResource() resource.Resource { return &httpDestinationResource{} }

func (r *httpDestinationResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_http_destination"
}

func (r *httpDestinationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "A custom HTTP destination (catalog entry `http.template`): each event is sent as a request you define.",
		Attributes: map[string]schema.Attribute{
			"id":   computedStr("Destination id."),
			"name": schema.StringAttribute{Required: true, Description: "Display name."},
			"config": schema.MapAttribute{Optional: true, Sensitive: true, ElementType: types.StringType,
				Description: "Secrets by name (letters, digits, `_`), read in the template as `{{ secret.<name> }}`. Sealed; the API returns no values."},
			"enabled": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true), Description: "Whether delivery is on."},
			"template": schema.StringAttribute{Required: true,
				Description: "The request as a JSON object: `method` (GET, POST, PUT, PATCH, DELETE), `url` (https; `{{ }}` only in the path and query), `headers`, `auth`, `body` or `bodies` (one body per event name; a trailing `*` is a prefix, `*` every other name), `batch`, `ratePerSec` and `purpose` (the consent purpose, lower case). Strings are templates over `{{ event.* }}`, `{{ consent.* }}` and `{{ secret.<name> }}`; a credential written as a literal is refused."},
			"events": schema.SetAttribute{Optional: true, ElementType: types.StringType,
				Description: "Event names to send (a trailing `*` is a prefix); unset = every event."},
			"field_map": schema.MapAttribute{Optional: true, ElementType: types.StringType,
				Description: "Attribute -> a source path (`traits.email`), or a rule as a JSON object text such as `{\"from\":\"attributes.price\",\"cast\":\"number\"}`, applied before the body is rendered."},
			"property_ids": schema.SetAttribute{Optional: true, ElementType: types.StringType,
				Description: "Only events of these properties are delivered; unset = every property."},
			"environments": schema.SetAttribute{Optional: true, ElementType: types.StringType,
				Description: "Only events of properties in these environments (`dev`, `staging`, `prod`) are delivered; unset = every environment."},
			"filter": schema.StringAttribute{Optional: true,
				Description: "A condition over the event as JSON, as on `bivrotha_destination`. Unset = every event."},
		},
	}
}

// jsonObject parses text as a JSON object.
func jsonObject(text string) (map[string]any, error) {
	var m map[string]any
	if err := json.Unmarshal([]byte(text), &m); err != nil || m == nil {
		return nil, fmt.Errorf("must be a JSON object")
	}
	return m, nil
}

func (m *httpDestinationModel) body(ctx context.Context) (map[string]any, error) {
	cfg := map[string]string{}
	m.Config.ElementsAs(ctx, &cfg, false)
	tpl, err := jsonObject(m.Template.ValueString())
	if err != nil {
		return nil, fmt.Errorf("template %w", err)
	}
	b := map[string]any{"catalogId": "http.template", "name": m.Name.ValueString(), "config": cfg, "template": tpl}
	for key, set := range map[string]types.Set{"events": m.Events, "propertyIds": m.PropertyIDs, "environments": m.Environments} {
		var vals []string
		set.ElementsAs(ctx, &vals, false)
		if len(vals) > 0 {
			sort.Strings(vals)
			b[key] = vals
		}
	}
	rules := map[string]string{}
	m.FieldMap.ElementsAs(ctx, &rules, false)
	if len(rules) > 0 {
		fm := map[string]any{}
		for k, v := range rules {
			if t := strings.TrimSpace(v); strings.HasPrefix(t, "{") {
				rule, err := jsonObject(t)
				if err != nil {
					return nil, fmt.Errorf("field_map %s %w", k, err)
				}
				fm[k] = rule
			} else {
				fm[k] = v
			}
		}
		b["fieldMap"] = fm
	}
	if f := strings.TrimSpace(m.Filter.ValueString()); f != "" {
		cond, err := jsonObject(f)
		if err != nil {
			return nil, fmt.Errorf("filter %w", err)
		}
		b["filter"] = cond
	}
	return b, nil
}

// sameJSON reports whether text holds the JSON value v.
func sameJSON(text string, v any) bool {
	var cur any
	return json.Unmarshal([]byte(text), &cur) == nil && reflect.DeepEqual(cur, v)
}

func (m *httpDestinationModel) fill(ctx context.Context, row map[string]any) {
	m.ID, m.Name = str(row, "id"), str(row, "name")
	if e, ok := row["enabled"].(bool); ok {
		m.Enabled = types.BoolValue(e)
	}
	list := func(key string, cur types.Set) types.Set {
		var vals []string
		if a, ok := row[key].([]any); ok {
			for _, v := range a {
				vals = append(vals, fmt.Sprint(v))
			}
		}
		if len(vals) == 0 && cur.IsNull() {
			return cur
		}
		set, _ := types.SetValueFrom(ctx, types.StringType, vals)
		return set
	}
	m.Events, m.PropertyIDs, m.Environments = list("events", m.Events), list("propertyIds", m.PropertyIDs), list("environments", m.Environments)
	if live, ok := row["template"].(map[string]any); ok && !sameJSON(m.Template.ValueString(), live) {
		b, _ := json.Marshal(live)
		m.Template = types.StringValue(string(b))
	}
	if live, ok := row["filter"].(map[string]any); !ok {
		m.Filter = types.StringNull()
	} else if !sameJSON(m.Filter.ValueString(), live) {
		b, _ := json.Marshal(live)
		m.Filter = types.StringValue(string(b))
	}
	// field_map: a rule keeps the configured text when it means the same JSON
	live, _ := row["fieldMap"].(map[string]any)
	if len(live) == 0 && m.FieldMap.IsNull() {
		return
	}
	cur := map[string]string{}
	m.FieldMap.ElementsAs(ctx, &cur, false)
	out := map[string]string{}
	for k, v := range live {
		if s, ok := v.(string); ok {
			out[k] = s
			continue
		}
		if c, have := cur[k]; have && sameJSON(c, v) {
			out[k] = c
			continue
		}
		b, _ := json.Marshal(v)
		out[k] = string(b)
	}
	m.FieldMap, _ = types.MapValueFrom(ctx, types.StringType, out)
}

func (r *httpDestinationResource) setEnabled(ctx context.Context, id string, on bool) error {
	return r.c.Do(ctx, http.MethodPatch, "destinations/"+id, nil, map[string]any{"enabled": on}, nil)
}

func (r *httpDestinationResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m httpDestinationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body, err := m.body(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Invalid destination", err.Error())
		return
	}
	var row map[string]any
	if err := r.c.Do(ctx, http.MethodPost, "destinations", nil, body, &row); err != nil {
		resp.Diagnostics.AddError("Create destination failed", err.Error())
		return
	}
	want := m.Enabled
	m.fill(ctx, row)
	if e, ok := row["enabled"].(bool); ok && e != want.ValueBool() {
		if err := r.setEnabled(ctx, m.ID.ValueString(), want.ValueBool()); err != nil {
			resp.Diagnostics.AddError("Set destination enabled failed", err.Error())
		}
	}
	m.Enabled = want
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	if !resp.Diagnostics.HasError() {
		r.markOne(ctx, &resp.Diagnostics, "destinations", m.Name.ValueString(), m.ID.ValueString())
	}
}

func (r *httpDestinationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m httpDestinationModel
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

func (r *httpDestinationResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m, st httpDestinationModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &st)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id := st.ID.ValueString()
	body, err := m.body(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Invalid destination", err.Error())
		return
	}
	if err := r.c.Do(ctx, http.MethodPut, "destinations/"+id, nil, body, nil); err != nil {
		resp.Diagnostics.AddError("Update destination failed", err.Error())
		return
	}
	if !m.Enabled.Equal(st.Enabled) {
		if err := r.setEnabled(ctx, id, m.Enabled.ValueBool()); err != nil {
			resp.Diagnostics.AddError("Set destination enabled failed", err.Error())
			return
		}
	}
	m.ID = st.ID
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	if !resp.Diagnostics.HasError() {
		// a rename moves the row: release the old name first, or it stays locked for good
		if st.Name.ValueString() != m.Name.ValueString() {
			r.releaseOne(ctx, &resp.Diagnostics, "destinations", st.Name.ValueString())
		}
		r.markOne(ctx, &resp.Diagnostics, "destinations", m.Name.ValueString(), m.ID.ValueString())
	}
}

func (r *httpDestinationResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m httpDestinationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if err := r.c.Do(ctx, http.MethodDelete, "destinations/"+m.ID.ValueString(), nil, nil, nil); err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Delete destination failed", err.Error())
	}
	if !resp.Diagnostics.HasError() {
		r.releaseOne(ctx, &resp.Diagnostics, "destinations", m.Name.ValueString())
	}
}

func (r *httpDestinationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
