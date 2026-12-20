# Installs the twelve listing_priors traits (what a seller usually lists, at what price, and what
# buyers accept). Traits the org already has keep their definition (merge defaults to true).
resource "bivrotha_computed_trait_set" "listing_priors" {
  name = "listing_priors"
}

# Pin a version, and write every trait as the set defines it.
resource "bivrotha_computed_trait_set" "conversation_signals" {
  name    = "conversation_signals"
  version = 1
  merge   = false
}
