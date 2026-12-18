terraform {
  required_providers {
    bivrotha = { source = "bivrotha/bivrotha" }
  }
}

# Or set BIVROTHA_API_URL, BIVROTHA_TOKEN and BIVROTHA_ORG (NET_* still work).
provider "bivrotha" {
  base_url = "https://app.bivrotha.com"
  org      = "00000000-0000-0000-0000-000000000000"
}
