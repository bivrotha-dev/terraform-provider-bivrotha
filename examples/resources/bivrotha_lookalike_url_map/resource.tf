resource "bivrotha_lookalike_url_map" "this" {
  rules = jsonencode([
    { pattern = "/c/{category}/*" },
    { pattern = "/listing/{itemId}" },
    { pattern = "/seller/{owner}" },
    { pattern = "/sale/*", category = "lifestyle.fashion" },
  ])
}
