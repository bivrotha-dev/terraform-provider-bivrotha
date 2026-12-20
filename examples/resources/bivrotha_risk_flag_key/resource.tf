resource "bivrotha_risk_flag_key" "third_party_fulfilment" {
  key         = "third_party_fulfilment"
  inert       = true
  description = "A seller fulfils through a third party; counts only once corroborated."
}
