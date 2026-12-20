# Read the field shipMode of listing_created events as the standard fulfilment aspect.
resource "bivrotha_aspect_mapping" "ship_mode" {
  event       = "listing_created"
  source_path = "/shipMode"
  aspect      = "marketplace_seller.fulfilment_method"
  value_map   = jsonencode({ self = "self_ship", drop = "dropship" })
}

# Numbers in your unit become the aspect's unit (height in inches -> centimetres), for every event.
resource "bivrotha_aspect_mapping" "height" {
  event       = "*"
  source_path = "/body/height"
  aspect      = "demographics.height_cm"
  unit        = "inch"
}
