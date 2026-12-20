package provider

import (
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Acceptance tests run only with TF_ACC=1 against a real workspace (BIVROTHA_API_URL, BIVROTHA_TOKEN,
// BIVROTHA_ORG; the NET_* names still work) and a terraform binary.
var accFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"bivrotha": providerserver.NewProtocol6WithError(New("test")()),
}

func accPreCheck(t *testing.T) {
	for _, k := range [][]string{
		{"BIVROTHA_API_URL", "NET_API_URL"},
		{"BIVROTHA_TOKEN", "BIVROTHA_API_TOKEN", "NET_API_TOKEN"},
		{"BIVROTHA_ORG", "NET_ORG"},
	} {
		if pick(types.StringNull(), k...) == "" {
			t.Fatalf("%s must be set for acceptance tests", k[0])
		}
	}
}

func TestAccAudienceAndTransformation(t *testing.T) {
	cfg := func(kmin int, op string) string {
		return `
resource "bivrotha_audience" "a" {
  name       = "tf-acc-audience"
  definition = jsonencode({ version = 2, root = { op = "leaf", predicate = { type = "recency", within_days = 30 } } })
  k_min      = ` + strconv.Itoa(kmin) + `
}
resource "bivrotha_transformation" "t" {
  name = "tf-acc-transform"
  kind = "dsl"
  spec = jsonencode({ ops = [{ op = "` + op + `", path = "/debug" }] })
}`
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { accPreCheck(t) },
		ProtoV6ProviderFactories: accFactories,
		Steps: []resource.TestStep{
			{Config: cfg(50, "remove"), Check: resource.TestCheckResourceAttr("bivrotha_audience.a", "k_min", "50")},
			{Config: cfg(100, "remove"), Check: resource.TestCheckResourceAttr("bivrotha_audience.a", "k_min", "100")},
			{ResourceName: "bivrotha_audience.a", ImportState: true, ImportStateVerify: true},
			{ResourceName: "bivrotha_transformation.t", ImportState: true, ImportStateVerify: true},
		},
	})
}

// EV-30: the property's time zone round-trips, updates in place and defaults to UTC.
func TestAccPropertyTimezone(t *testing.T) {
	cfg := func(tz string) string {
		attr := ""
		if tz != "" {
			attr = `timezone = "` + tz + `"`
		}
		return `resource "bivrotha_property" "p" {
  environment = "dev"
  ` + attr + `
}`
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { accPreCheck(t) },
		ProtoV6ProviderFactories: accFactories,
		Steps: []resource.TestStep{
			{Config: cfg(""), Check: resource.TestCheckResourceAttr("bivrotha_property.p", "timezone", "UTC")},
			{Config: cfg("America/Los_Angeles"), Check: resource.TestCheckResourceAttr("bivrotha_property.p", "timezone", "America/Los_Angeles")},
			{ResourceName: "bivrotha_property.p", ImportState: true, ImportStateVerify: true},
		},
	})
}

// EV-80, EV-83: the organization's cluster cap round-trips and updates in place, and a property gets its own
// rules that import back.
func TestAccIdentityRulesCapAndProperty(t *testing.T) {
	cfg := func(cap int) string {
		return `
resource "bivrotha_identity_rules" "org" {
  priority    = ["account_id", "property_id"]
  cluster_cap = ` + strconv.Itoa(cap) + `
}
resource "bivrotha_property" "p" {
  environment = "dev"
}
resource "bivrotha_identity_rules" "prop" {
  property_id = bivrotha_property.p.id
  priority    = ["account_id"]
}`
	}
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { accPreCheck(t) },
		ProtoV6ProviderFactories: accFactories,
		Steps: []resource.TestStep{
			{Config: cfg(3), Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("bivrotha_identity_rules.org", "cluster_cap", "3"),
				resource.TestCheckResourceAttrPair("bivrotha_identity_rules.prop", "property_id", "bivrotha_property.p", "id"),
			)},
			{Config: cfg(20), Check: resource.TestCheckResourceAttr("bivrotha_identity_rules.org", "cluster_cap", "20")},
			{ResourceName: "bivrotha_identity_rules.prop", ImportState: true, ImportStateVerify: true},
		},
	})
}
