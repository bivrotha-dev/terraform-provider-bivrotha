package provider

import "github.com/hashicorp/terraform-plugin-framework/datasource"

// bivrotha_catalogs: all recommendation catalogs as a JSON list.
func newCatalogsListDataSource() datasource.DataSource {
	return listDS("catalogs", "catalogs", "All recommendation catalogs.")()
}
