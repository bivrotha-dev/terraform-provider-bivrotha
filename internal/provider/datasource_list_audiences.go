package provider

import "github.com/hashicorp/terraform-plugin-framework/datasource"

// bivrotha_audiences: all audiences as a JSON list.
func newAudiencesListDataSource() datasource.DataSource {
	return listDS("audiences", "audiences", "All audiences.")()
}
