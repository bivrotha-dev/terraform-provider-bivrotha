---
page_title: "bivrotha_member_policy Resource - bivrotha"
subcategory: ""
---

# bivrotha_member_policy (Resource)

The org's member policy (one per org): purposes it may process at all; events whose purposes fall outside it are dropped. Destroy leaves it in place (clearing it would drop every event).
API: GET/PUT `/api/v1/consent/member-policy`.

Import with the fixed id `member_policy`.

## Example Usage

```terraform
resource "bivrotha_member_policy" "this" {
  allowed_purposes = ["analytics", "personalization"]
  licensing        = false
}
```

## Schema

- `allowed_purposes` (List of String, required) Purposes the org may process (any accepted spelling).
- `licensing` (Boolean) Whether the org licenses data to the network. Default false.
