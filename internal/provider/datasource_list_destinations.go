package provider

import "github.com/hashicorp/terraform-plugin-framework/datasource"

// bivrotha_destinations: all destinations as a JSON list.
func newDestinationsListDataSource() datasource.DataSource {
	return listDS("destinations", "destinations", "All destinations.")()
}
