package provider

import "github.com/hashicorp/terraform-plugin-framework/datasource"

// bivrotha_computed_traits: all computed traits as a JSON list.
func newComputedTraitsListDataSource() datasource.DataSource {
	return listDS("computed_traits", "computed-traits", "All computed traits.")()
}
