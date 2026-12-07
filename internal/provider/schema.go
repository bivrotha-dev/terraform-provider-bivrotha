package provider

import (
	"errors"
	"context"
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
	ID             types.String `tfsdk:"id"`
	EventName      types.String `tfsdk:"event_name"`
	JSONSchema     types.String `tfsdk:"json_schema"`
	DefaultSharing types.String `tfsdk:"default_sharing"`
	Version        types.Int64  `tfsdk:"version"`
	Status         types.String `tfsdk:"status"`
}

func newSchemaResource() resource.Resource { return &schemaResource{} }

func (r *schemaResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_schema"
}

func (r *schemaResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "An event schema. Each change publishes a new version. Destroy removes every version of the event's schema and its mappings.",
		Attributes: map[string]schema.Attribute{
			"id":              computedStr("Same as event_name."),
			"event_name":      schema.StringAttribute{Required: true, Description: "Event name (snake/dot case).", PlanModifiers: replaceStr()},
			"json_schema":     schema.StringAttribute{Required: true, Description: "JSON Schema as a JSON object string (use jsonencode)."},
			"default_sharing": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("private"), Description: "private or network."},
			"version":         schema.Int64Attribute{Computed: true, Description: "Latest version."},
			"status":          schema.StringAttribute{Computed: true, Description: "Schema status."},
		},
	}
}

func (m *schemaModel) fill(row map[string]any) {
	m.EventName, m.DefaultSharing, m.Status = str(row, "eventName"), str(row, "defaultSharing"), str(row, "status")
	m.ID = m.EventName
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
}

func getSchema(ctx context.Context, c *Client, name string) (map[string]any, error) {
	var row map[string]any
	err := c.Do(ctx, http.MethodGet, "schemas", url.Values{"event": {name}}, nil, &row)
	if isNotFound(err) {
		return nil, nil
	}
	return row, err
}

func (r *schemaResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m schemaModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	row, err := getSchema(ctx, r.c, m.ID.ValueString())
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
	err := r.c.Do(ctx, http.MethodDelete, "schemas", url.Values{"event": {m.EventName.ValueString()}}, nil, nil)
	var ae *APIError
	if err != nil && !(errors.As(err, &ae) && ae.Status == http.StatusNotFound) {
		resp.Diagnostics.AddError("Delete schema failed", err.Error())
	}
}

func (r *schemaResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
