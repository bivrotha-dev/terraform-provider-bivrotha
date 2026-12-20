resource "bivrotha_audience_destination" "newsletter" {
  destination_id = bivrotha_destination.mailer.id
  audience_id    = bivrotha_audience.subscribers.id
  config         = jsonencode({ list_id = "123" })
  events         = ["audience_entered", "audience_exited"]
}
