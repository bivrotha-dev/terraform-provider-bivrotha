# Terraform Provider for Bivrotha

Manage Bivrotha properties, sources, destinations, audiences, event schemas and transformations as code with Terraform. Same coverage as `net apply`.

## Install

Not on the Terraform Registry yet. Build it and point Terraform at the binary:

```sh
git clone https://github.com/bivrotha-dev/terraform-provider-bivrotha && cd terraform-provider-bivrotha && go install .
```

```hcl
# ~/.terraformrc
provider_installation {
  dev_overrides { "bivrotha/bivrotha" = "/Users/you/go/bin" }
  direct {}
}
```

## Usage

```hcl
terraform {
  required_providers {
    bivrotha = { source = "bivrotha/bivrotha" }
  }
}

provider "bivrotha" {} # reads NET_API_URL, NET_API_TOKEN, NET_ORG; or set base_url, token, org

resource "bivrotha_schema" "order_placed" {
  event_name  = "order.placed"
  json_schema = jsonencode({ type = "object", required = ["order_id"] })
}
```

Resources: `bivrotha_property`, `bivrotha_source`, `bivrotha_destination`, `bivrotha_audience`, `bivrotha_schema`, `bivrotha_transformation`. Data sources: `bivrotha_property`, `bivrotha_schema`. See [docs/](docs/index.md) for every attribute and [examples/](examples/).

Destinations return 503 until the destinations service is deployed ([K3](https://bivrotha.com/docs/known-issues#k3)).

## Development

```sh
go vet ./... && go test ./...         # unit tests against a fake API
TF_ACC=1 go test ./internal/provider  # acceptance tests: needs terraform and NET_API_URL/NET_API_TOKEN/NET_ORG
```

## Documentation

- [Management API reference](https://bivrotha.com/docs/management-api)
- [SDK matrix](https://bivrotha.com/docs/sdks)
- [Known issues](https://bivrotha.com/docs/known-issues)
- Changelog: https://bivrotha.com/docs/changelog

## License

Apache-2.0.

This repository is a read-only mirror of the package in the Bivrotha monorepo. Open issues here; changes land upstream and sync automatically.
