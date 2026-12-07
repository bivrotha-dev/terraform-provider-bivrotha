terraform {
  required_providers {
    bivrotha = { source = "bivrotha/bivrotha" }
  }
}

# Or set NET_API_URL, NET_API_TOKEN and NET_ORG (the same variables `net apply` reads).
provider "bivrotha" {
  base_url = "https://app.bivrotha.com"
  org      = "00000000-0000-0000-0000-000000000000"
}
