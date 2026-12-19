resource "bivrotha_http_destination" "consent_sync" {
  name   = "Consent sync"
  config = { api_key = var.partner_api_key }
  events = ["consent_*"]
  template = jsonencode({
    method  = "PUT"
    url     = "https://api.example.com/people/{{ event.subject }}"
    headers = { "X-Api-Key" = "{{ secret.api_key }}" }
    purpose = "analytics"
    bodies = {
      "*" = {
        email_sha = "{{ event.attributes.email | trim | lower | sha256 }}"
        at        = "{{ event.occurred_at | unix }}"
      }
    }
  })
  field_map = {
    plan = jsonencode({ from = "traits.plan", default = "free" })
    who  = "subject"
  }
}
