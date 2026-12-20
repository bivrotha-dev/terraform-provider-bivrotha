package provider

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

// DX-71: the provider registers every resource it manages in the config safety net (PUT config/state),
// the same table `bivrotha apply` writes. The row carries the tool name in `source`, so locks, the
// "Managed by code" note, approvals and drift marks apply to Terraform- and Pulumi-managed resources,
// and the dashboard says "managed by Terraform". The row's kind and name are the ones the CLI uses
// (sdk/cli/src/apply/kinds/<kind>.ts key()); testdata/config_keys.json is generated from those.

// defaultSource is the `source` label of a provider that is not told another one; the Pulumi bridge
// sets "pulumi" (sdk/pulumi/provider/resources.go).
const defaultSource = "terraform"

// tool is the part of Source before ':' when it is terraform or pulumi, else terraform: the value of
// the x-config-apply header.
func (c *Client) tool() string {
	if t, _, _ := strings.Cut(c.Source, ":"); t == "terraform" || t == "pulumi" {
		return t
	}
	return "terraform"
}

func (c *Client) source() string {
	if c.Source == "" {
		return defaultSource
	}
	return c.Source
}

// digestOf is the sha256 of the canonical JSON (sorted keys) of body.
func digestOf(body any) string {
	b, _ := json.Marshal(normalize(body))
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// markManaged records kind/name as managed by this provider. An older server without /config/state
// answers 404, which is ignored (like the CLI's optional404).
func (c *Client) markManaged(ctx context.Context, kind, name string, body any) error {
	err := c.Do(ctx, http.MethodPut, "config/state", nil, vals{
		"source":    c.source(),
		"locked":    c.Lock,
		"changes":   []any{},
		"resources": []any{vals{"kind": kind, "name": name, "digest": digestOf(body)}},
	}, nil)
	if isNotFound(err) {
		return nil
	}
	return err
}

// releaseManaged drops the row of a resource the provider destroyed.
func (c *Client) releaseManaged(ctx context.Context, kind, name string) error {
	err := c.Do(ctx, http.MethodPut, "config/state", nil, vals{
		"source":    c.source(),
		"changes":   []any{},
		"resources": []any{},
		"released":  []any{vals{"kind": kind, "name": name}},
	}, nil)
	if isNotFound(err) {
		return nil
	}
	return err
}

// managedWarn turns a failed mark/release into a warning: the resource itself was written, so the
// apply must not fail (it would taint the resource), but the practitioner is told the lock is missing.
func managedWarn(diags *diag.Diagnostics, what string, err error) {
	if err != nil {
		diags.AddWarning("Could not record "+what+" in the config safety net", err.Error()+"; the resource is applied but not locked or tracked as managed by code")
	}
}

// managedKind is the config kind of a resource and how the CLI keys it.
type managedKind struct {
	kind string
	key  func(v vals) string
}

func keyName(v vals) string               { return sv(v, "name") }
func keyProperty(v vals) string           { return sv(v, "propertyId") }
func keyConst(s string) func(vals) string { return func(vals) string { return s } }
func orElse(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

// managedKinds maps a docResource type to its config kind. A resource without an entry has no
// config-file kind (service accounts, vault keys, lookalikes, ...), so there is nothing to register.
var managedKinds = map[string]managedKind{
	"api_key":                 {"keys", keyName},
	"catalog":                 {"catalog", keyName},
	"catalog_category_map":    {"catalogCategoryMap", func(v vals) string { return sv(v, "category") }},
	"catalog_feed":            {"catalogFeeds", func(v vals) string { return sv(v, "catalog") + ":" + sv(v, "url") }},
	"catalog_synonyms":        {"catalogSynonyms", func(v vals) string { return sv(v, "term") }},
	"catalog_triggers":        {"catalog_triggers", keyConst("default")},
	"computed_trait":          {"computedTraits", keyName},
	"computed_trait_set":      {"computedTraitSets", keyName},
	"connector_source":        {"connectors", func(v vals) string { return sv(v, "connector") + "/" + sv(v, "sourceKey") }},
	"consent_category_map":    {"consentCategoryMap", keyProperty},
	"consent_region_group":    {"consentGroups", keyName},
	"consent_scope":           {"consentScope", keyConst("default")},
	"consent_settings":        {"consent", keyProperty},
	"consent_signing_keys":    {"consentKeys", keyProperty},
	"dashboard":               {"dashboards", keyName},
	"custom_aspect":           {"customAspects", func(v vals) string { return sv(v, "key") }},
	"event_policy":            {"eventPolicy", keyProperty},
	"experiment":              {"experiments", keyName},
	"flag":                    {"flags", func(v vals) string { return sv(v, "propertyId") + "/" + sv(v, "key") }},
	"handoff":                 {"handoff", keyProperty},
	"hostname":                {"hostnames", func(v vals) string { return strings.ToLower(sv(v, "hostname")) }},
	"identity_kind":           {"identityKinds", keyName},
	"identity_rules":          {"identityRules", keyConst("default")},
	"journey":                 {"journeys", keyName},
	"journey_settings":        {"journeySettings", keyConst("default")},
	"lookalike_config":        {"lookalike", keyConst("default")},
	"lookalike_url_map":       {"lookalikeUrlMap", keyConst("default")},
	"member":                  {"users", func(v vals) string { return sv(v, "email") + "@" + orElse(sv(v, "propertyId"), "*") }},
	"member_policy":           {"memberPolicy", keyConst("default")},
	"milestones":              {"milestones", keyConst("default")},
	"monitor":                 {"monitors", keyName},
	"network_controls":        {"networkControls", keyProperty},
	"org":                     {"org", keyConst("default")},
	"prediction":              {"predictions", keyName},
	"preference_centre":       {"preferenceCentre", keyConst("default")},
	"preference_definition":   {"preferenceDefinitions", func(v vals) string { return sv(v, "key") }},
	"preference_topic":        {"preferenceTopics", func(v vals) string { return sv(v, "key") }},
	"profile_change_settings": {"profileChanges", keyConst("default")},
	"profile_panel":           {"profilePanel", keyConst("default")},
	"profile_state_rules":     {"profileStateRules", func(v vals) string { return orElse(sv(v, "propertyId"), "org") }},
	"property_app_clients":    {"propertyAppClients", keyProperty},
	"property_origins":        {"propertyOrigins", keyProperty},
	"property_write_proof":    {"propertyWriteProof", keyProperty},
	"report":                  {"reports", keyName},
	"risk_flag_key":           {"riskFlagKeys", func(v vals) string { return sv(v, "key") }},
	"recommend_settings":      {"recommend_settings", keyConst("default")},
	"recommendation_slot":     {"recommendationSlots", keyName},
	"rights_policy":           {"rightsPolicy", keyConst("default")},
	"role":                    {"roles", keyName},
	"service_account":         {"serviceAccounts", keyName},
	"webhook":                 {"webhooks", func(v vals) string { return sv(v, "url") }},
	"schema_settings": {"schemaSettings", func(v vals) string {
		return orElse(sv(v, "propertyId"), "org") + "/" + sv(v, "eventName")
	}},
	"sdk_config":           {"sdkConfig", keyProperty},
	"warehouse_connection": {"warehouseConnections", keyName},
	"warehouse_export":     {"warehouseExports", keyName},
	"warehouse_model":      {"warehouseModels", keyName},
}

// schemaKey is the state key of an event schema: `<property|org>/<event name>` (EV-57).
func schemaKey(propertyID, eventName string) string {
	return orElse(propertyID, "org") + "/" + eventName
}

// markOne and releaseOne are the calls of the hand-written resources (property, source, destination,
// audience, schema, transformation). Their digest covers kind, name and id: nothing reads it back, as the
// provider keeps its own state to diff against.
func (b *base) markOne(ctx context.Context, diags *diag.Diagnostics, kind, name, id string) {
	managedWarn(diags, kind+"/"+name, b.c.markManaged(ctx, kind, name, vals{"kind": kind, "name": name, "id": id}))
}

func (b *base) releaseOne(ctx context.Context, diags *diag.Diagnostics, kind, name string) {
	managedWarn(diags, kind+"/"+name, b.c.releaseManaged(ctx, kind, name))
}
