package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"reflect"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/float64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/float64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// docResource is a resource described by data instead of a hand-written model: the config-as-code kinds
// (flags, predictions, journeys, identity rules, handoff, warehouse models, members, connector sources) are
// small documents with uneven API shapes, so each declares its fields and four API functions and shares the
// CRUD plumbing here. Values cross the API as map[string]any keyed by API field name.

type fieldKind int

const (
	kString fieldKind = iota
	kBool
	kNumber
	kStrings    // list of strings
	kJSON       // a JSON document held as a string (use jsonencode)
	kMapStrings // map of lists of strings (RC-63)
)

type field struct {
	tf, api   string
	kind      fieldKind
	required  bool
	sensitive bool
	writeOnly bool // never read back (secrets); kept from config
	replace   bool // changing it recreates the resource
	computed  bool // read-only, always from the API (strings only)
	def       any  // default for an optional field (string, bool or float64)
	desc      string
}

type vals = map[string]any

// keptErr is returned by a del that left the resource in effect on purpose; destroy turns it into a warning.
type keptErr string

func (k keptErr) Error() string { return string(k) }

type docResource struct {
	base
	typ, desc string
	fields    []field
	// id derives the resource id from values (after write); nil means use the API row's "id".
	id func(v vals) string
	// fromID seeds key fields from an imported id.
	fromID func(id string) vals
	read   func(ctx context.Context, c *Client, v vals) (vals, error) // live row (API keys) or nil when gone
	write  func(ctx context.Context, c *Client, v vals, prior vals) (vals, error)
	del    func(ctx context.Context, c *Client, v vals) error
	// deleteNote is shown as a warning on destroy when the API cannot really delete (e.g. pauses instead).
	deleteNote string
	// deprecated, when set, marks the whole resource type deprecated in the schema.
	deprecated string
}

func (r *docResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + r.typ
}

func (r *docResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs := map[string]schema.Attribute{"id": computedStr("Resource id.")}
	for _, f := range r.fields {
		opt := !f.required && !f.computed
		comp := f.computed || (opt && f.def != nil)
		switch f.kind {
		case kBool:
			a := schema.BoolAttribute{Required: f.required, Optional: opt, Computed: comp, Description: f.desc}
			if d, ok := f.def.(bool); ok {
				a.Default = booldefault.StaticBool(d)
			}
			if f.replace {
				a.PlanModifiers = []planmodifier.Bool{boolplanmodifier.RequiresReplace()}
			}
			attrs[f.tf] = a
		case kNumber:
			a := schema.Float64Attribute{Required: f.required, Optional: opt, Computed: comp, Description: f.desc}
			if d, ok := f.def.(float64); ok {
				a.Default = float64default.StaticFloat64(d)
			}
			if f.replace {
				a.PlanModifiers = []planmodifier.Float64{float64planmodifier.RequiresReplace()}
			}
			attrs[f.tf] = a
		case kStrings:
			a := schema.ListAttribute{ElementType: types.StringType, Required: f.required, Optional: opt, Description: f.desc}
			if f.replace {
				a.PlanModifiers = []planmodifier.List{listplanmodifier.RequiresReplace()}
			}
			attrs[f.tf] = a
		case kMapStrings:
			attrs[f.tf] = schema.MapAttribute{ElementType: types.ListType{ElemType: types.StringType}, Optional: opt, Required: f.required, Description: f.desc}
		default: // kString, kJSON
			a := schema.StringAttribute{Required: f.required, Optional: opt, Computed: comp, Sensitive: f.sensitive, Description: f.desc}
			if d, ok := f.def.(string); ok {
				a.Default = stringdefault.StaticString(d)
			}
			if f.replace {
				a.PlanModifiers = []planmodifier.String{stringplanmodifier.RequiresReplace()}
			}
			attrs[f.tf] = a
		}
	}
	resp.Schema = schema.Schema{Description: r.desc, Attributes: attrs, DeprecationMessage: r.deprecated}
}

// --- tftypes <-> Go ---

func isMap(t tftypes.Type) bool {
	_, ok := t.(tftypes.Map)
	return ok
}

func toGo(v tftypes.Value) any {
	if !v.IsKnown() || v.IsNull() {
		return nil
	}
	switch {
	case v.Type().Is(tftypes.String):
		var s string
		_ = v.As(&s)
		return s
	case v.Type().Is(tftypes.Bool):
		var b bool
		_ = v.As(&b)
		return b
	case v.Type().Is(tftypes.Number):
		var f big.Float
		_ = v.As(&f)
		x, _ := f.Float64()
		return x
	case isMap(v.Type()):
		var m map[string]tftypes.Value
		_ = v.As(&m)
		out := map[string]any{}
		for k, e := range m {
			out[k] = toGo(e)
		}
		return out
	default:
		var l []tftypes.Value
		_ = v.As(&l)
		out := []any{}
		for _, e := range l {
			out = append(out, toGo(e))
		}
		return out
	}
}

func fromGo(t tftypes.Type, x any) tftypes.Value {
	if x == nil {
		return tftypes.NewValue(t, nil)
	}
	switch {
	case t.Is(tftypes.String):
		return tftypes.NewValue(t, fmt.Sprint(x))
	case t.Is(tftypes.Bool):
		b, _ := x.(bool)
		return tftypes.NewValue(t, b)
	case t.Is(tftypes.Number):
		switch n := x.(type) {
		case float64:
			return tftypes.NewValue(t, big.NewFloat(n))
		case int:
			return tftypes.NewValue(t, big.NewFloat(float64(n)))
		}
		return tftypes.NewValue(t, nil)
	case isMap(t):
		el := t.(tftypes.Map).ElementType
		out := map[string]tftypes.Value{}
		if xs, ok := x.(map[string]any); ok {
			for k, e := range xs {
				out[k] = fromGo(el, e)
			}
		}
		return tftypes.NewValue(t, out)
	default:
		el := t.(tftypes.List).ElementType
		out := []tftypes.Value{}
		if xs, ok := x.([]any); ok {
			for _, e := range xs {
				out = append(out, fromGo(el, e))
			}
		}
		return tftypes.NewValue(t, out)
	}
}

// apiVals converts a plan/state object into API values; JSON fields are decoded. Unknown/null fields are absent.
func (r *docResource) apiVals(raw tftypes.Value) (vals, map[string]tftypes.Value, error) {
	m := map[string]tftypes.Value{}
	if err := raw.As(&m); err != nil {
		return nil, nil, err
	}
	v := vals{}
	for _, f := range r.fields {
		x := toGo(m[f.tf])
		if x == nil {
			continue
		}
		if f.kind == kJSON {
			var doc any
			if err := json.Unmarshal([]byte(x.(string)), &doc); err != nil {
				return nil, nil, fmt.Errorf("%s must be JSON: %w", f.tf, err)
			}
			x = doc
		}
		v[f.api] = x
	}
	if id := toGo(m["id"]); id != nil {
		v["$id"] = id
	}
	return v, m, nil
}

// stateFrom builds the new state: config values win (no inconsistent results), unknowns and (when fromAPI)
// readable fields come from the API row; JSON keeps the prior text when it is semantically equal.
func (r *docResource) stateFrom(t tftypes.Type, cur map[string]tftypes.Value, row vals, id string, fromAPI bool) tftypes.Value {
	at := t.(tftypes.Object).AttributeTypes
	out := map[string]tftypes.Value{"id": tftypes.NewValue(tftypes.String, id)}
	for _, f := range r.fields {
		c := cur[f.tf]
		live, has := row[f.api]
		// On read, an optional field the config leaves unset stays null (no perpetual diff); set ones track drift.
		take := !f.writeOnly && has && (f.computed || (fromAPI && (!c.IsNull() || f.required || f.def != nil)) || !c.IsKnown())
		switch {
		case !take && c.IsKnown():
			out[f.tf] = c
		case !take:
			out[f.tf] = tftypes.NewValue(at[f.tf], nil)
		case f.kind == kJSON:
			prior := toGo(c)
			if p, ok := prior.(string); ok {
				var pd any
				if json.Unmarshal([]byte(p), &pd) == nil && reflect.DeepEqual(pd, normalize(live)) {
					out[f.tf] = c
					continue
				}
			}
			b, _ := json.Marshal(live)
			out[f.tf] = tftypes.NewValue(tftypes.String, string(b))
		default:
			out[f.tf] = fromGo(at[f.tf], normalize(live))
		}
	}
	return tftypes.NewValue(t, out)
}

func (r *docResource) idOf(v vals, row vals) string {
	if r.id != nil {
		return r.id(v)
	}
	if row != nil && row["id"] != nil {
		return fmt.Sprint(row["id"])
	}
	return fmt.Sprint(v["$id"])
}

// mark registers the resource in the config safety net (DX-71); a type without a config kind is skipped.
func (r *docResource) mark(ctx context.Context, v vals, diags *diag.Diagnostics) {
	mk, ok := managedKinds[r.typ]
	if !ok {
		return
	}
	body := vals{}
	for _, f := range r.fields { // a secret never reaches the digest
		if x, has := v[f.api]; has && !f.sensitive && !f.writeOnly {
			body[f.api] = x
		}
	}
	managedWarn(diags, r.typ, r.c.markManaged(ctx, mk.kind, mk.key(v), body))
}

func (r *docResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	v, cur, err := r.apiVals(req.Plan.Raw)
	if err == nil {
		var row vals
		if row, err = r.write(ctx, r.c, v, nil); err == nil {
			resp.State.Raw = r.stateFrom(req.Plan.Raw.Type(), cur, row, r.idOf(v, row), false)
			r.mark(ctx, v, &resp.Diagnostics)
			return
		}
	}
	resp.Diagnostics.AddError("Create "+r.typ+" failed", err.Error())
}

func (r *docResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	v, cur, err := r.apiVals(req.State.Raw)
	if err != nil {
		resp.Diagnostics.AddError("Read "+r.typ+" failed", err.Error())
		return
	}
	id, _ := v["$id"].(string)
	if r.fromID != nil && id != "" {
		for k, x := range r.fromID(id) {
			if _, ok := v[k]; !ok {
				v[k] = x
			}
		}
	}
	row, err := r.read(ctx, r.c, v)
	if err != nil {
		resp.Diagnostics.AddError("Read "+r.typ+" failed", err.Error())
		return
	}
	if row == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	for k, x := range v { // imported key fields the API row lacks
		if _, ok := row[k]; !ok && k != "$id" {
			row[k] = x
		}
	}
	resp.State.Raw = r.stateFrom(req.State.Raw.Type(), cur, row, id, true)
}

func (r *docResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	v, cur, err := r.apiVals(req.Plan.Raw)
	if err != nil {
		resp.Diagnostics.AddError("Update "+r.typ+" failed", err.Error())
		return
	}
	prior, _, err := r.apiVals(req.State.Raw)
	if err != nil {
		resp.Diagnostics.AddError("Update "+r.typ+" failed", err.Error())
		return
	}
	v["$id"] = prior["$id"]
	row, err := r.write(ctx, r.c, v, prior)
	if err != nil {
		resp.Diagnostics.AddError("Update "+r.typ+" failed", err.Error())
		return
	}
	resp.State.Raw = r.stateFrom(req.Plan.Raw.Type(), cur, row, r.idOf(v, row), false)
	r.mark(ctx, v, &resp.Diagnostics)
}

func (r *docResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	v, _, err := r.apiVals(req.State.Raw)
	if err == nil && r.del != nil {
		err = r.del(ctx, r.c, v)
	}
	var kept keptErr
	if errors.As(err, &kept) {
		resp.Diagnostics.AddWarning("Destroy of "+r.typ, kept.Error())
		return
	}
	if err != nil && !isNotFound(err) {
		resp.Diagnostics.AddError("Delete "+r.typ+" failed", err.Error())
		return
	}
	if r.deleteNote != "" {
		resp.Diagnostics.AddWarning("Destroy of "+r.typ, r.deleteNote)
	}
	if mk, ok := managedKinds[r.typ]; ok {
		managedWarn(&resp.Diagnostics, r.typ, r.c.releaseManaged(ctx, mk.kind, mk.key(v)))
	}
}

func (r *docResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
