package provider

import "github.com/hashicorp/terraform-plugin-framework/datasource"

// bivrotha_consent_purposes: the consent purpose vocabulary as a JSON list.
func newConsentPurposesListDataSource() datasource.DataSource {
	return listDS("consent_purposes", "consent/purposes", "The consent purpose vocabulary.", "purposes")()
}
