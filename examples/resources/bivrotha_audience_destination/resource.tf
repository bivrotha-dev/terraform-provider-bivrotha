resource "bivrotha_audience_destination" "newsletter" {
  destination_id = bivrotha_destination.mailer.id
  audience_id    = bivrotha_audience.subscribers.id
  config         = jsonencode({ list_id = "123" })
  events         = ["audience_entered", "audience_exited"]
}

# a signed webhook for one audience; the secret is known after create
resource "bivrotha_audience_destination" "relay" {
  audience_id = bivrotha_audience.subscribers.id
  url         = "https://hooks.example.com/audiences"
  events      = ["audience_entered", "audience_exited"]
}
