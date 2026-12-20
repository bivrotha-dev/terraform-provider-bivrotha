# Tell the people who saved an item when its price drops by 10% or more (MK-44).
resource "bivrotha_journey" "price_drop" {
  name   = "price-drop"
  status = "live"
  definition = jsonencode({
    entry = {
      type         = "catalog"
      catalog      = "shop"
      change       = "price_dropped"
      min_drop_pct = 10
      audience     = { interaction = ["item_saved", "item_added"], window_days = 30 }
    }
    start = "tell"
    steps = {
      tell = {
        type        = "send"
        destination = "email"
        template    = "price-drop"
        purpose     = "advertising"
        data = {
          item  = "{{trigger.attributes.item_id}}"
          price = "{{trigger.attributes.price}}"
          was   = "{{trigger.attributes.previous_price}}"
        }
        recommend = { strategy = "similar", limit = 3, anchor = "entry_item" }
        next      = "done"
      }
      done = { type = "exit" }
    }
  })
}
