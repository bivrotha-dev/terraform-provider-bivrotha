# Terraform Provider for Bivrotha

Manage Bivrotha properties, sources, destinations, audiences, event schemas and transformations as code with Terraform.

## Usage

```hcl
terraform {
  required_providers {
    bivrotha = { source = "bivrotha/bivrotha" }
  }
}

provider "bivrotha" {} # reads NET_API_URL, NET_API_TOKEN, NET_ORG

resource "bivrotha_schema" "order_placed" {
  event_name  = "order.placed"
  json_schema = jsonencode({ type = "object", required = ["order_id"] })
}
```

See [docs/](docs/index.md) for every resource and data source, and [examples/](examples/).

## Development

```sh
go vet ./... && go test ./...         # unit tests against a fake API
TF_ACC=1 go test ./internal/provider  # acceptance tests: needs terraform and NET_API_URL/NET_API_TOKEN/NET_ORG
```

This repository is a read-only mirror of the provider in the Bivrotha monorepo. Open issues here; changes land upstream and sync automatically.
