resource "bivrotha_property_origins" "desktop" {
  property_id = bivrotha_property.app.id
  origins     = ["native", "tauri://localhost"]
}
