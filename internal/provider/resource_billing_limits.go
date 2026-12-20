package provider

import (
	"context"
	"net/http"
	"sort"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// billingLimitsRow reads the org's limits as the API answers them, without this month's figures (the
// overage and each budget's use change on their own, so they would show as drift). Budgets are sorted by
// scope and id, so state compares stably.
func billingLimitsRow(ctx context.Context, c *Client, _ vals) (vals, error) {
	var out struct {
		MonthlySpendCapUsd *float64 `json:"monthlySpendCapUsd"`
		OnCap              string   `json:"onCap"`
		LookupBudgets      []vals   `json:"lookupBudgets"`
	}
	if err := c.Do(ctx, http.MethodGet, "billing/limits", nil, nil, &out); err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	budgets := make([]any, 0, len(out.LookupBudgets))
	for _, b := range out.LookupBudgets {
		budgets = append(budgets, map[string]any{
			"scope": b["scope"], "id": b["id"], "monthlyLookupBudget": b["monthlyLookupBudget"],
		})
	}
	sort.Slice(budgets, func(i, j int) bool {
		a, b := budgets[i].(map[string]any), budgets[j].(map[string]any)
		return sv(a, "scope")+"/"+sv(a, "id") < sv(b, "scope")+"/"+sv(b, "id")
	})
	row := vals{"onCap": out.OnCap, "lookupBudgets": budgets, "monthlySpendCapUsd": nil}
	if out.MonthlySpendCapUsd != nil {
		row["monthlySpendCapUsd"] = *out.MonthlySpendCapUsd
	}
	return row, nil
}

// billingLimitsBody is the PUT body. The configuration is the whole truth: a cap left out is null (no
// cap) and budgets left out are an empty list, so removing an argument removes the limit.
func billingLimitsBody(v vals) vals {
	budgets := v["lookupBudgets"]
	if budgets == nil {
		budgets = []any{}
	}
	return vals{"monthlySpendCapUsd": v["monthlySpendCapUsd"], "onCap": v["onCap"], "lookupBudgets": budgets}
}

func newBillingLimitsResource() resource.Resource {
	return &docResource{
		typ: "billing_limits",
		desc: "The org's spend cap and lookup budgets (OP-38). monthly_spend_cap_usd is the most overage, in USD, a month " +
			"may bill (0 never bills past the plan; leave it out for no cap); on_cap says what happens at 100% of it: " +
			"alert (notices only), block_reads (lookups answer 429 quota_exceeded with scope spend_cap) or non_personal " +
			"(lookups answer without a profile, personalized false, and are not counted). lookup_budgets is a JSON list " +
			"of {scope: property|key, id, monthlyLookupBudget}: a key or property over its budget answers 429 with scope " +
			"key_budget or property_budget, the others still answer. Events are never blocked by the cap. There is one per " +
			"org; destroy removes the cap and every budget. An org that pays through another org cannot set it " +
			"(409 billed_by_linked_org): set it on the payer. Needs org.manage.",
		fields: []field{
			{tf: "monthly_spend_cap_usd", api: "monthlySpendCapUsd", kind: kNumber, desc: "The most overage, in USD, a month may bill; 0 never bills past the plan; unset is no cap."},
			{tf: "on_cap", api: "onCap", def: "alert", desc: "At 100% of the cap: alert, block_reads or non_personal."},
			{tf: "lookup_budgets", api: "lookupBudgets", kind: kJSON, desc: "JSON list (jsonencode) of {scope = \"property\" or \"key\", id = the property or key id, monthlyLookupBudget = lookups a UTC month may count}. Unset is no budgets."},
		},
		id:     func(vals) string { return "billing_limits" },
		fromID: func(string) vals { return vals{} },
		read:   billingLimitsRow,
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			if err := c.Do(ctx, http.MethodPut, "billing/limits", nil, billingLimitsBody(v), nil); err != nil {
				return nil, err
			}
			return billingLimitsRow(ctx, c, v)
		},
		del: func(ctx context.Context, c *Client, _ vals) error {
			return c.Do(ctx, http.MethodPut, "billing/limits", nil,
				vals{"monthlySpendCapUsd": nil, "onCap": "alert", "lookupBudgets": []any{}}, nil)
		},
	}
}
