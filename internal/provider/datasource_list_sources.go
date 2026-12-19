package provider

import "github.com/hashicorp/terraform-plugin-framework/datasource"

// bivrotha_sources: all sources as a JSON list.
func newSourcesListDataSource() datasource.DataSource {
	return listDS("sources", "sources", "All sources.")()
}
