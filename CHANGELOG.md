# Changelog

All notable changes to this SDK. Format: [Keep a Changelog](https://keepachangelog.com/en/1.1.0/); versions follow [semver](https://semver.org/) (see STABILITY.md).

## [0.5.0] - 2026-12-22

### Added

- Resource `bivrotha_analytics_dimension` (AJ-92): one attribute path kept on every stored event, `event` (default `*`) and `path`, over `/api/v1/analytics/dimensions`. It reads the set, adds or removes its own pair and writes it back, so other dimensions stay; import as `<event>:<path>`. `bivrotha_analytics_dimensions` stays the whole list.
- Resource `bivrotha_lookalike_url_map` (RC-98): the org's URL map for lookalike landing pages (`rules`, at most 200, first match wins), over `/api/v1/lookalike/url-map`.
- `bivrotha_computed_trait` takes `group_by`, `max_keys`, `k`, `ratio`, `currency` and `convert` (F-P15), `agg = "top_k"` and `"ratio"`, and `window_days = 0` for a lifetime total; `event` and `window_days` are optional in the schema (a ratio has neither; the API still requires them for the other aggregates).
- Resource `bivrotha_interest_settings` (PF-33, PF-34, PF-37): event weights, private half-lives, what a purchase does to an interest and the event attributes that become private kinds. `bivrotha_profile_change_settings` takes `interest_rules`, `kinds_disabled` and `score_deltas` (PF-106); `bivrotha_property` takes `interest_attributes`.
- Resource `bivrotha_connector_inbound`: the inbound mapping of a signed-envelope source (`inbound` rules by `<object>.<verb>`, `unmapped` drop or keep, `trust_person_id`), applied with PATCH `/api/v1/connectors/{connector}/{sourceKey}`.
- `bivrotha_member` destroy removes the person from the organization (DELETE `/api/v1/users/{id}`; the API answers 200 with a removal summary, older servers 204, both are accepted). It is refused while the person holds other grants in the org, because the API removes a member with all of them.
- Resources `bivrotha_webhook`, `bivrotha_report`, `bivrotha_dashboard`, `bivrotha_role`, `bivrotha_retention_policy`, `bivrotha_hostname`, `bivrotha_alert_channel`, `bivrotha_journey_settings` and `bivrotha_api_key` (DX-67): the kinds `bivrotha apply` already reads from the file. `bivrotha_api_key` manages the metadata of a key (create adopts the live key of that name; the secret is never in state); `bivrotha_alert_channel.target` is write-only.
- The provider registers each resource it manages in the config safety net (`PUT /api/v1/config/state`, `source` `terraform`) after create and update, and releases it on destroy, so locks (`409 managed_by_code`, "Managed by Terraform"), approvals and drift marks apply to Terraform-managed resources. New provider arguments `lock` (default `true`, env `BIVROTHA_LOCK`) and `source` (default `terraform`, env `BIVROTHA_SOURCE`). The key of each registered resource is the one `bivrotha apply` uses. A server without `/config/state` is ignored; a failed registration is a warning.
- Writes send `x-config-apply` with the tool's name (`terraform`, or `pulumi` from the Pulumi package), so the provider's own writes are not marked as drift.

- Resource `bivrotha_aspect_mapping` (PUT/GET/DELETE `/api/v1/aspects/mappings`; import as `<event>|<source_path>|<aspect>`): which standard aspect a field of your events is, with an optional `value_map` and a source `unit`, so you keep your own field names.
- `bivrotha_org` has `support_access` (`allowed`, `on_approval` or `never`, default `on_approval`): whether Bivrotha staff may ask for time-boxed access to the org. Applying sets it; every request and use is in the audit log as `operator.*`.
- `bivrotha_warehouse_export` takes `include` (the profile sections each row holds), `include_derived`, `csv_formula_guard` and `contract_version` (the column contract the files follow; changing it moves the export in place).
- Resources `bivrotha_service_account` (POST/PATCH/DELETE `/api/v1/service-accounts`; tokens stay with the CLI and API) and `bivrotha_scim_group_mappings` (GET/PUT `/api/v1/scim/group-mappings`; one per org). `bivrotha_member` takes `purposes` and `collaboration_id`.
- Resource `bivrotha_property_app_clients` (GET/PUT `/api/v1/properties/{id}/app-clients`; import by property id): a property's native apps (`app_clients`) and what a public-key call with no Origin must prove (`app_write_mode`: `open`, `visitor_token`, `attested`).
- `bivrotha_destination` takes `group_id` and `group_match`: a destination of one group receives only that group's events. Changing either replaces the destination.
- Resource `bivrotha_milestones` (GET/PUT `/api/v1/milestones`; import by the fixed id `milestones`): the org's first-time events in stage order, with the stage aspect.
- `bivrotha_property.guest_retention_days` (1 to 395): how long an anonymous profile of the property is kept after its last event.
- `bivrotha_identity_rules.shared_device_weight` (0 to 1, default 0.5): how much an anonymous event from a device that carried more than one account counts.
- Resource `bivrotha_custom_aspect` (PUT/GET/DELETE `/api/v1/aspects/custom/{key}`; import by key `x.<name>`): an aspect your org defines for itself. Sends `If-Match` with the stored ETag; the type cannot change (changing it recreates the aspect).
- Resource `bivrotha_org` (PATCH `/api/v1/orgs/{id}`): the org's notice contacts by category (`technical_contacts`, `billing_contacts`, `security_contacts`, `privacy_contacts`; up to 10 emails each). A category left out is empty and goes to the org owners; destroy leaves the org as it is.
- Resource `bivrotha_property_origins` (GET/PUT `/api/v1/properties/{id}/origins`; import by property id): the extension, desktop-webview and `native` origins a property accepts besides its websites.

## 0.4.0 - 2026-12-18

### Added

- Resource `bivrotha_aspect_override` (PUT/DELETE `/api/v1/aspects/{key}/override`; import by aspect key). Sends `If-Match` with the stored ETag; a 412 asks you to refresh.
- A 402 `plan_upgrade_required` now reads as "<feature> needs the <requiredPlan> plan" in diagnostics.

### Fixed

- List data sources expose the row count as `total`: Terraform reserves `count`, which made the provider schema fail validation.

## [Unreleased]

### Removed

- **Breaking** Resources `bivrotha_flag` and `bivrotha_experiment` (run `terraform state rm` for any in your state), and `variant_strategies` on `bivrotha_recommendation_slot`.

### Added

- Resources `bivrotha_lookalike_config` and `bivrotha_lookalike_seed`.
- `bivrotha_catalog_feed`: `field_map` (JSON column mapping) and a sensitive computed `hook_token`. Changing `url`, `format`, `mode`, `every_minutes` or `field_map` now updates the feed in place (PATCH) and keeps its id and hook token; only `catalog` replaces it.
- Resources `bivrotha_recommendation_slot`, `bivrotha_catalog_feed`, `bivrotha_computed_trait`,
  `bivrotha_warehouse_export`, `bivrotha_preference_definition`; list data sources for properties,
  audiences, destinations, sources, catalogs, slots, computed traits, warehouse connections and
  consent purposes; provider `approval_id` (x-config-approval).
- Reads `BIVROTHA_API_URL`, `BIVROTHA_TOKEN`, `BIVROTHA_ORG`; the `NET_*` names stay as fallbacks.
- Resources for properties, sources, destinations, audiences, schemas, transformations, flags, predictions, journeys, identity rules, handoff, warehouse models and connections, experiments, catalogs, consent settings, SDK config, event policy and schema settings.

### Changed

- A `bvk_` or `bvp_` value as `token` (or `BIVROTHA_TOKEN`) is refused with `not_a_management_token`; the message never holds the token.
