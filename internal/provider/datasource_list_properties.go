package provider

import "github.com/hashicorp/terraform-plugin-framework/datasource"

// bivrotha_properties: all properties of the org as a JSON list.
func newPropertiesListDataSource() datasource.DataSource {
	return listDS("properties", "properties", "All properties of the org.")()
}
