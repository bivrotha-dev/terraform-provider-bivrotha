# Terraform Provider for Bivrotha

Manage Bivrotha properties, sources, destinations, audiences, event schemas, transformations, flags, predictions, journeys, identity rules, network handoff, warehouse models, connections and exports, members, connector sources, experiments, recommendation catalogs, slots and feeds, computed traits, preference definitions, consent settings and SDK config as code with Terraform. A Pulumi package is generated from this provider. Which `bivrotha apply` YAML kind each resource matches is in [config coverage](https://bivrotha.com/docs/reference/config-coverage).

<!-- facts:terraform-coverage:terraform:start -->
Resources (106): `bivrotha_account_export_schedule`, `bivrotha_alert_channel`, `bivrotha_alert_rule`, `bivrotha_analytics_dimension`, `bivrotha_analytics_dimensions`, `bivrotha_analytics_monitor`, `bivrotha_analytics_settings`, `bivrotha_api_key`, `bivrotha_aspect_domain_override`, `bivrotha_aspect_mapping`, `bivrotha_aspect_override`, `bivrotha_attribution_code`, `bivrotha_attribution_settings`, `bivrotha_attribution_touch_type`, `bivrotha_audience`, `bivrotha_audience_destination`, `bivrotha_billing_identity`, `bivrotha_billing_limits`, `bivrotha_campaign_link`, `bivrotha_catalog`, `bivrotha_catalog_category_map`, `bivrotha_catalog_feed`, `bivrotha_catalog_synonyms`, `bivrotha_catalog_triggers`, `bivrotha_completeness_set`, `bivrotha_computed_trait`, `bivrotha_computed_trait_set`, `bivrotha_connector_inbound`, `bivrotha_connector_source`, `bivrotha_consent_category_map`, `bivrotha_consent_region_group`, `bivrotha_consent_scope`, `bivrotha_consent_settings`, `bivrotha_consent_signing_keys`, `bivrotha_custom_aspect`, `bivrotha_dashboard`, `bivrotha_destination`, `bivrotha_event_policy`, `bivrotha_event_unit`, `bivrotha_experiment`, `bivrotha_explain_template`, `bivrotha_flag`, `bivrotha_function_destination`, `bivrotha_group_benchmark`, `bivrotha_group_token_policy`, `bivrotha_handoff`, `bivrotha_hostname`, `bivrotha_http_destination`, `bivrotha_identity_kind`, `bivrotha_identity_rules`, `bivrotha_interest_alias`, `bivrotha_interest_settings`, `bivrotha_journey`, `bivrotha_journey_settings`, `bivrotha_log_drain`, `bivrotha_lookalike_config`, `bivrotha_lookalike_seed`, `bivrotha_lookalike_url_map`, `bivrotha_mapping`, `bivrotha_mapping_values`, `bivrotha_member`, `bivrotha_member_policy`, `bivrotha_milestones`, `bivrotha_monitor`, `bivrotha_network_controls`, `bivrotha_org`, `bivrotha_org_policy`, `bivrotha_prediction`, `bivrotha_preference_centre`, `bivrotha_preference_definition`, `bivrotha_preference_topic`, `bivrotha_profile_change_settings`, `bivrotha_profile_panel`, `bivrotha_profile_state_rules`, `bivrotha_property`, `bivrotha_property_app_clients`, `bivrotha_property_conversions`, `bivrotha_property_group`, `bivrotha_property_origins`, `bivrotha_property_write_proof`, `bivrotha_pull_source`, `bivrotha_recommend_settings`, `bivrotha_recommendation_slot`, `bivrotha_report`, `bivrotha_retention_policy`, `bivrotha_rights_policy`, `bivrotha_risk_flag_key`, `bivrotha_role`, `bivrotha_schema`, `bivrotha_schema_settings`, `bivrotha_scim_group_mappings`, `bivrotha_score`, `bivrotha_sdk_config`, `bivrotha_sender_domain`, `bivrotha_service_account`, `bivrotha_service_account_federation`, `bivrotha_service_account_token`, `bivrotha_source`, `bivrotha_team`, `bivrotha_team_grant`, `bivrotha_transformation`, `bivrotha_vault_key`, `bivrotha_warehouse_connection`, `bivrotha_warehouse_export`, `bivrotha_warehouse_model`, `bivrotha_webhook`.

Data sources (12): `bivrotha_audiences`, `bivrotha_catalog_owners`, `bivrotha_catalogs`, `bivrotha_computed_traits`, `bivrotha_consent_purposes`, `bivrotha_destinations`, `bivrotha_properties`, `bivrotha_property`, `bivrotha_recommendation_slots`, `bivrotha_schema`, `bivrotha_sources`, `bivrotha_warehouse_connections`.
<!-- facts:terraform-coverage:terraform:end -->

## Usage

```hcl
terraform {
  required_providers {
    bivrotha = { source = "bivrotha/bivrotha" }
  }
}

provider "bivrotha" {} # reads BIVROTHA_API_URL, BIVROTHA_TOKEN, BIVROTHA_ORG (NET_* still work); or set base_url, token, org

resource "bivrotha_schema" "order_placed" {
  event_name  = "order.placed"
  json_schema = jsonencode({ type = "object", required = ["order_id"] })
}
```

Set `confirm_environment = "prod"` on the provider (or `BIVROTHA_CONFIRM_ENV=prod`) to allow flag writes to prod properties.

When the org requires four eyes for sensitive kinds, set `config_approval = "<approval id>"` (or `BIVROTHA_CONFIG_APPROVAL`) to an approved request covering the change; it is sent as `x-config-approval`.

To relabel, re-purpose or disable a standard aspect for the org, use `bivrotha_aspect_override` (key = `domain.name`, import by key).

See [docs/](docs/index.md) for every resource and data source, and [examples/](examples/).

## Development

```sh
go vet ./... && go test ./...         # unit tests against a fake API
TF_ACC=1 go test ./internal/provider  # acceptance tests: needs terraform and BIVROTHA_API_URL/BIVROTHA_TOKEN/BIVROTHA_ORG
```

## Documentation

- [Management API reference](https://bivrotha.com/docs/management-api)
- [SDK matrix](https://bivrotha.com/docs/sdks)
- [Known issues](https://bivrotha.com/docs/known-issues)
- Changelog: https://bivrotha.com/docs/changelog

## License

Apache-2.0.

This repository is a read-only mirror of the package in the Bivrotha monorepo. Open issues [here](https://github.com/bivrotha-dev/bivrotha-terraform/issues/new?template=sdk.yml); changes land upstream and sync automatically.
