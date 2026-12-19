package provider

import "github.com/hashicorp/terraform-plugin-framework/datasource"

// bivrotha_warehouse_connections: all warehouse connections (no secrets) as a JSON list.
func newWarehouseConnectionsListDataSource() datasource.DataSource {
	return listDS("warehouse_connections", "warehouse/connections", "All warehouse connections (no secrets).")()
}
