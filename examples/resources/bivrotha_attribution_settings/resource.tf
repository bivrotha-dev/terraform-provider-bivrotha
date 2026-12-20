# Touches from a chat community's domain report as "Community"; any touch that carries a referral code as "Partners".
resource "bivrotha_attribution_settings" "this" {
  channel_rules = jsonencode([
    { channel = "Community", when = { referrerHost = ["example-chat.com"] } },
    { channel = "Partners", when = { code = "any" } },
  ])
  code_params = ["ref", "referral_code", "partner", "via"]
}
