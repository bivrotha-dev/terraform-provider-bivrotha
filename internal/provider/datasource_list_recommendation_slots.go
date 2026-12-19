package provider

import "github.com/hashicorp/terraform-plugin-framework/datasource"

// bivrotha_recommendation_slots: all recommendation slots as a JSON list.
func newRecommendationSlotsListDataSource() datasource.DataSource {
	return listDS("recommendation_slots", "catalogs/slots", "All recommendation slots.")()
}
