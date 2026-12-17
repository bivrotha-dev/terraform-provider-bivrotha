package provider

import (
	"os"
	"strconv"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Acceptance tests run only with TF_ACC=1 against a real workspace (NET_API_URL, NET_API_TOKEN, NET_ORG) and a terraform binary.
var accFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"bivrotha": providerserver.NewProtocol6WithError(New("test")()),
}

func accPreCheck(t *testing.T) {
	for _, k := range []string{"NET_API_URL", "NET_API_TOKEN", "NET_ORG"} {
		if os.Getenv(k) == "" {
			t.Fatalf("%s must be set for acceptance tests", k)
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

