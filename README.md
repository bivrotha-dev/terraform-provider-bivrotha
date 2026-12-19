# Terraform Provider for Bivrotha

Manage Bivrotha properties, sources, destinations, audiences, event schemas, transformations, flags, predictions, journeys, identity rules, network handoff, warehouse models, connections and exports, members, connector sources, experiments, recommendation catalogs, slots and feeds, computed traits, preference definitions, consent settings and SDK config as code with Terraform. This is the same coverage as `bivrotha apply`, and a Pulumi package is generated from this provider.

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

This repository is a read-only mirror of the package in the Bivrotha monorepo. Open issues here; changes land upstream and sync automatically.
