# Two brands of one organisation, each its own identity space: the same person on an acme property and on a
# zen property is two profiles, and a member limited to a group sees only its properties.
resource "bivrotha_property_group" "acme" {
  name             = "acme"
  selector         = "brand=acme"
  isolate_profiles = true
}

resource "bivrotha_property_group" "zen" {
  name             = "zen"
  selector         = "brand=zen"
  isolate_profiles = true
}
