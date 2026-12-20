package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// DX-67: the resources that cover the same kinds as `bivrotha apply` (webhooks, reports, dashboards,
// roles, retention, hostnames, alert channels, journey settings, API key metadata).
func TestDX67ResourcesDeclareTheirFields(t *testing.T) {
	for name, mk := range map[string]func() resource.Resource{
		"webhook":          newWebhookResource,
		"report":           newReportResource,
		"dashboard":        newDashboardResource,
		"role":             newRoleResource,
		"retention_policy": newRetentionPolicyResource,
		"hostname":         newHostnameResource,
		"alert_channel":    newAlertChannelResource,
		"journey_settings": newJourneySettingsResource,
		"api_key":          newApiKeyResource,
	} {
		var m resource.MetadataResponse
		mk().Metadata(context.Background(), resource.MetadataRequest{ProviderTypeName: "bivrotha"}, &m)
		if m.TypeName != "bivrotha_"+name {
			t.Errorf("%s: type %s", name, m.TypeName)
		}
		var s resource.SchemaResponse
		mk().Schema(context.Background(), resource.SchemaRequest{}, &s)
		if s.Diagnostics.HasError() {
			t.Errorf("%s: schema: %v", name, s.Diagnostics)
		}
	}
}

func TestRetentionPolicyIDAndScope(t *testing.T) {
	r := newRetentionPolicyResource().(*docResource)
	v := vals{"purpose": "analytics", "region": "EU", "days": 90.0}
	if id := r.id(v); id != "*/analytics/*/EU" {
		t.Fatalf("id: %s", id)
	}
	back := r.fromID("*/analytics/*/EU")
	if !jsonEqual(back, vals{"purpose": "analytics", "region": "EU"}) {
		t.Fatalf("fromID: %v", back)
	}
}

func TestAlertChannelTargetIsWriteOnly(t *testing.T) {
	r := newAlertChannelResource().(*docResource)
	for _, f := range r.fields {
		if f.tf == "target" && !(f.writeOnly && f.sensitive && f.replace) {
			t.Fatalf("target must be write-only, sensitive and replace: %+v", f)
		}
	}
}
