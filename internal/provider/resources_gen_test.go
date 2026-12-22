package provider

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// The provider's types before the one-file-per-resource split; a new one is added here.
var wantResources = []string{
	"bivrotha_account_export_schedule", "bivrotha_alert_channel", "bivrotha_alert_rule",
	"bivrotha_analytics_dimension", "bivrotha_analytics_dimensions", "bivrotha_analytics_monitor", "bivrotha_analytics_settings",
	"bivrotha_api_key", "bivrotha_aspect_domain_override",
	"bivrotha_aspect_mapping", "bivrotha_aspect_override", "bivrotha_attribution_code",
	"bivrotha_attribution_settings", "bivrotha_attribution_touch_type",
	"bivrotha_audience", "bivrotha_audience_destination", "bivrotha_billing_identity",
	"bivrotha_billing_limits", "bivrotha_campaign_link", "bivrotha_catalog", "bivrotha_catalog_category_map",
	"bivrotha_catalog_feed", "bivrotha_catalog_synonyms", "bivrotha_catalog_triggers",
	"bivrotha_completeness_set", "bivrotha_computed_trait", "bivrotha_computed_trait_set", "bivrotha_connector_inbound",
	"bivrotha_connector_source", "bivrotha_consent_category_map",
	"bivrotha_consent_region_group", "bivrotha_consent_scope", "bivrotha_consent_settings",
	"bivrotha_consent_signing_keys", "bivrotha_custom_aspect", "bivrotha_dashboard",
	"bivrotha_destination", "bivrotha_event_policy", "bivrotha_event_unit", "bivrotha_experiment",
	"bivrotha_explain_template", "bivrotha_flag", "bivrotha_function_destination",
	"bivrotha_group_benchmark", "bivrotha_group_token_policy", "bivrotha_handoff", "bivrotha_hostname",
	"bivrotha_http_destination", "bivrotha_identity_kind", "bivrotha_identity_rules",
	"bivrotha_interest_alias", "bivrotha_interest_settings", "bivrotha_journey",
	"bivrotha_journey_settings", "bivrotha_log_drain",
	"bivrotha_lookalike_config", "bivrotha_lookalike_seed", "bivrotha_lookalike_url_map", "bivrotha_mapping",
	"bivrotha_mapping_values", "bivrotha_member", "bivrotha_member_policy", "bivrotha_milestones",
	"bivrotha_monitor", "bivrotha_network_controls", "bivrotha_org",
	"bivrotha_org_policy",
	"bivrotha_prediction", "bivrotha_preference_centre", "bivrotha_preference_definition",
	"bivrotha_preference_topic", "bivrotha_profile_change_settings", "bivrotha_profile_panel",
	"bivrotha_profile_state_rules", "bivrotha_property", "bivrotha_property_app_clients",
	"bivrotha_property_conversions", "bivrotha_property_group",
	"bivrotha_property_origins", "bivrotha_property_write_proof", "bivrotha_pull_source",
	"bivrotha_recommend_settings", "bivrotha_recommendation_slot", "bivrotha_report",
	"bivrotha_retention_policy", "bivrotha_rights_policy", "bivrotha_risk_flag_key", "bivrotha_role",
	"bivrotha_schema",
	"bivrotha_schema_settings", "bivrotha_scim_group_mappings", "bivrotha_score", "bivrotha_sdk_config",
	"bivrotha_sender_domain", "bivrotha_service_account", "bivrotha_service_account_federation", "bivrotha_service_account_token", "bivrotha_source",
	"bivrotha_team", "bivrotha_team_grant",
	"bivrotha_transformation", "bivrotha_vault_key", "bivrotha_warehouse_connection",
	"bivrotha_warehouse_export", "bivrotha_warehouse_model", "bivrotha_webhook",
}

var wantDataSources = []string{
	"bivrotha_audiences", "bivrotha_catalog_owners", "bivrotha_catalogs", "bivrotha_computed_traits", "bivrotha_consent_purposes",
	"bivrotha_destinations", "bivrotha_properties", "bivrotha_property", "bivrotha_recommendation_slots",
	"bivrotha_schema", "bivrotha_sources", "bivrotha_warehouse_connections",
}

func TestProviderRegistersTheSameTypesAsBeforeTheSplit(t *testing.T) {
	ctx := context.Background()
	p := &bivrothaProvider{}
	var res, ds []string
	for _, f := range p.Resources(ctx) {
		var m resource.MetadataResponse
		f().Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "bivrotha"}, &m)
		res = append(res, m.TypeName)
	}
	for _, f := range p.DataSources(ctx) {
		var m datasource.MetadataResponse
		f().Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "bivrotha"}, &m)
		ds = append(ds, m.TypeName)
	}
	sort.Strings(res)
	sort.Strings(ds)
	if !reflect.DeepEqual(res, wantResources) {
		t.Errorf("resources:\n got %v\nwant %v", res, wantResources)
	}
	if !reflect.DeepEqual(ds, wantDataSources) {
		t.Errorf("data sources:\n got %v\nwant %v", ds, wantDataSources)
	}
}

// Every constructor in the package is in resources_gen.go and nothing else is: a new file that is
// not listed fails here with the command that lists it.
func TestGeneratedListsAreUpToDate(t *testing.T) {
	re := regexp.MustCompile(`(?m)^func (new\w+(?:Resource\(\) resource\.Resource|DataSource\(\) datasource\.DataSource))\b`)
	name := regexp.MustCompile(`^new\w+`)
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || f == "resources_gen.go" {
			continue
		}
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllSubmatch(src, -1) {
			want = append(want, name.FindString(string(m[1])))
		}
	}
	gen, err := os.ReadFile("resources_gen.go")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, m := range regexp.MustCompile(`(?m)^\t\t(new\w+),$`).FindAllSubmatch(gen, -1) {
		got = append(got, string(m[1]))
	}
	sort.Strings(want)
	sort.Strings(got)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("resources_gen.go is stale: run `go generate ./...` in sdk/terraform\n got %v\nwant %v", got, want)
	}
}
