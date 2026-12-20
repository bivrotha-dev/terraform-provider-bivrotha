# Bill at most 50 USD of overage a month; at the cap lookups answer without a profile.
resource "bivrotha_billing_limits" "this" {
  monthly_spend_cap_usd = 50
  on_cap                = "non_personal"

  # One key may count at most 100,000 lookups a month; the others keep answering.
  lookup_budgets = jsonencode([
    { scope = "key", id = bivrotha_service_account.batch_job.id, monthlyLookupBudget = 100000 },
  ])
}
