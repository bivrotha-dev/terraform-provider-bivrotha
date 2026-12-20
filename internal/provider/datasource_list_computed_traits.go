package provider

import "github.com/hashicorp/terraform-plugin-framework/datasource"

// bivrotha_computed_traits: all computed traits as a JSON list; each row carries its build state
// (status pending, backfilling or ready, backfill, coverage; PF-85).
func newComputedTraitsListDataSource() datasource.DataSource {
	return listDS("computed_traits", "computed-traits", "All computed traits, each with its build state: `status` (pending, backfilling or ready), `backfill` and `coverage`.")()
}
