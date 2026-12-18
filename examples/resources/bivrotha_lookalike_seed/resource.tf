resource "bivrotha_lookalike_seed" "vips" {
  name   = "vips"
  source = "segment"
  ref    = bivrotha_audience.vips.id
}
