package provider

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// PUT /schemas (upsert, appends a version), GET and DELETE /schemas?event=.
type schemaResource struct{ base }

type schemaModel struct {
	ID              types.String `tfsdk:"id"`
	EventName       types.String `tfsdk:"event_name"`
	PropertyID      types.String `tfsdk:"property_id"`
	JSONSchema      types.String `tfsdk:"json_schema"`
	DefaultSharing  types.String `tfsdk:"default_sharing"`
	InterestContext types.String `tfsdk:"interest_context"`
	Version         types.Int64  `tfsdk:"version"`
	Status          types.String `tfsdk:"status"`
}

func newSchemaResource() resource.Resource { return &schemaResource{} }

func (r *schemaResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_schema"
}

func (r *schemaResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "An event schema, org-wide or (property_id) one property's own. Each change publishes a new version. Destroy removes every version of the event's schema and its mappings; a property's schema only its own.",
		Attributes: map[string]schema.Attribute{
			"id":               computedStr("Same as event_name, or <property_id>/<event_name> for a property's schema."),
			"event_name":       schema.StringAttribute{Required: true, Description: "Event name (snake/dot case).", PlanModifiers: replaceStr()},
			"property_id":      schema.StringAttribute{Optional: true, Description: "Property this schema is for (EV-57). Unset: org-wide. A property's own schema of an event replaces the org's for that property, and has its own versions. Changing it creates a new resource.", PlanModifiers: replaceStr()},
			"json_schema":      schema.StringAttribute{Required: true, Description: "JSON Schema as a JSON object string (use jsonencode). A top-level money property feeds a revenue stream with x-bv-revenue = {stream = \"gmv\"}."},
			"default_sharing":  schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("private"), Description: "private or network."},
			"interest_context": schema.StringAttribute{Optional: true, Description: "How events of this name build interests (MK-6): buy, sell, source or none. Unset: the vocabulary's default, which is buy for an unknown name. sell and source interests are kept apart from the person's own taste and never shared."},
			"version":          schema.Int64Attribute{Computed: true, Description: "Latest version."},
			"status":           schema.StringAttribute{Computed: true, Description: "Schema status."},
		},
	}
}

func (m *schemaModel) fill(row map[string]any) {
	m.EventName, m.DefaultSharing, m.Status = str(row, "eventName"), str(row, "defaultSharing"), str(row, "status")
	m.PropertyID = str(row, "propertyId")
	if v, ok := row["interestContext"].(string); ok && v != "" {
		m.InterestContext = types.StringValue(v)
	} else {
		m.InterestContext = types.StringNull()
	}
	m.ID = types.StringValue(scopedID(m.PropertyID.ValueString(), m.EventName.ValueString()))
	m.JSONSchema = jsonValue(m.JSONSchema, row["jsonSchema"])
	if v, ok := row["version"].(float64); ok {
		m.Version = types.Int64Value(int64(v))
	}
}

func (r *schemaResource) put(ctx context.Context, m *schemaModel) error {
	js, err := parseJSONObject(m.JSONSchema)
	if err != nil {
		return err
	}
	var row map[string]any
	body := map[string]any{"eventName": m.EventName.ValueString(), "jsonSchema": js, "defaultSharing": m.DefaultSharing.ValueString()}
	if p := m.PropertyID.ValueString(); p != "" {
		body["propertyId"] = p
	}
	if c := m.InterestContext.ValueString(); c != "" {
		body["interestContext"] = c
	}
	if err := r.c.Do(ctx, http.MethodPut, "schemas", nil, body, &row); err != nil {
		return err
	}
	m.fill(row)
	return nil
}

func (r *schemaResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m schemaModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.put(ctx, &m); err != nil {
		resp.Diagnostics.AddError("Put schema failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	if !resp.Diagnostics.HasError() {
		r.markOne(ctx, &resp.Diagnostics, "schemas", schemaKey(m.PropertyID.ValueString(), m.EventName.ValueString()), m.ID.ValueString())
	}
}

func (r *schemaResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var m schemaModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.put(ctx, &m); err != nil {
		resp.Diagnostics.AddError("Put schema failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
	if !resp.Diagnostics.HasError() {
		r.markOne(ctx, &resp.Diagnostics, "schemas", schemaKey(m.PropertyID.ValueString(), m.EventName.ValueString()), m.ID.ValueString())
	}
}

// getSchema reads the property's own schema of the event (property set) or the org-wide one. The
// API resolves a property's read to the org's schema when it has none of its own: that is not this
// resource's state, so it reads as gone.
func getSchema(ctx context.Context, c *Client, name, property string) (map[string]any, error) {
	var row map[string]any
	query := url.Values{"event": {name}}
	if property != "" {
		query.Set("propertyId", property)
	}
	err := c.Do(ctx, http.MethodGet, "schemas", query, nil, &row)
	if isNotFound(err) {
		return nil, nil
	}
	if err == nil && property != "" {
		if own, _ := row["propertyId"].(string); own != property {
			return nil, nil
		}
	}
	return row, err
}

func (r *schemaResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m schemaModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	property, name := splitScopedID(m.ID.ValueString())
	row, err := getSchema(ctx, r.c, name, property)
	if err != nil {
		resp.Diagnostics.AddError("Read schema failed", err.Error())
		return
	}
	if row == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	m.fill(row)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}

func (r *schemaResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var m schemaModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Removes every version of the event's schema and its mappings.
	query := url.Values{"event": {m.EventName.ValueString()}}
	if p := m.PropertyID.ValueString(); p != "" {
		query.Set("propertyId", p)
	}
	err := r.c.Do(ctx, http.MethodDelete, "schemas", query, nil, nil)
	var ae *APIError
	if err != nil && !(errors.As(err, &ae) && ae.Status == http.StatusNotFound) {
		resp.Diagnostics.AddError("Delete schema failed", err.Error())
	}
	if !resp.Diagnostics.HasError() {
		r.releaseOne(ctx, &resp.Diagnostics, "schemas", schemaKey(m.PropertyID.ValueString(), m.EventName.ValueString()))
	}
}

func (r *schemaResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
