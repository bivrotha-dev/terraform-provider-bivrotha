package provider

import (
	"context"
	"errors"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// orgContactCategories are the notice contact categories: the Terraform attribute is "<category>_contacts".
var orgContactCategories = []string{"technical", "billing", "security", "privacy"}

// orgContactsBody is the PATCH body: every category, a category the config leaves out declared empty,
// and the staff-access setting (the attribute defaults to the API default, on_approval).
func orgContactsBody(v vals) vals {
	contacts := vals{}
	for _, k := range orgContactCategories {
		if xs, ok := v[k+"Contacts"].([]any); ok {
			contacts[k] = xs
		} else {
			contacts[k] = []any{}
		}
	}
	body := vals{"contacts": contacts}
	// EV-52: an attribute left out clears the reporting currency (null)
	if s, ok := v["reportingCurrency"].(string); ok && s != "" {
		body["reportingCurrency"] = s
	} else {
		body["reportingCurrency"] = nil
	}
	if s, ok := v["supportAccess"].(string); ok && s != "" {
		body["supportAccess"] = s
	}
	return body
}

// orgContactsRow is a row in the resource's own field names, from the API's `contacts` object and
// its `supportAccess` setting.
func orgContactsRow(contacts map[string]any, supportAccess string, reportingCurrency string) vals {
	out := vals{}
	if reportingCurrency != "" {
		out["reportingCurrency"] = reportingCurrency
	}
	for _, k := range orgContactCategories {
		if xs, ok := contacts[k]; ok {
			out[k+"Contacts"] = xs
		}
	}
	if supportAccess != "" {
		out["supportAccess"] = supportAccess
	}
	return out
}

func newOrgResource() resource.Resource {
	path := func(c *Client) (string, error) {
		if c.Org == "" {
			return "", errors.New("bivrotha_org needs an org: set the provider's org or BIVROTHA_ORG")
		}
		return "orgs/" + c.Org, nil
	}
	return &docResource{
		typ:        "org",
		desc:       "The org's settings kept as code: whether Bivrotha staff may ask for access to it (support access), and who Bivrotha emails about it (notice contacts). technical: deprecations, incidents, key expiry; billing: quota warnings and invoices; security: incidents and breaches; privacy: breaches, sub-processor changes, DPA updates. Up to 10 addresses each; a category left out is empty and goes to the org owners. Applying sets (and so confirms) the contacts.",
		deleteNote: "Destroy leaves the org and its notice contacts as they are.",
		fields: []field{
			{tf: "support_access", api: "supportAccess", kind: kString, def: "on_approval", desc: "Whether Bivrotha staff may ask for access to this org: allowed (a time-boxed grant is active at once), on_approval (an owner approves each grant; the default) or never. A break-glass grant approved by two operators works under every setting and is always flagged. Every request and use is in the audit log as operator.*."},
			{tf: "reporting_currency", api: "reportingCurrency", kind: kString, desc: "EV-52: the ISO 4217 currency events are also stored and reported in (revenue totals, lifetime value, lookalike seeds). A code with no daily rate is refused (unknown_currency). Left out, none is set."},
			{tf: "technical_contacts", api: "technicalContacts", kind: kStrings, desc: "Deprecations, incidents, API key expiry and index status (up to 10 emails)."},
			{tf: "billing_contacts", api: "billingContacts", kind: kStrings, desc: "Quota warnings at 80, 95 and 100 percent, and invoices (up to 10 emails)."},
			{tf: "security_contacts", api: "securityContacts", kind: kStrings, desc: "Security incidents and breach notices (up to 10 emails)."},
			{tf: "privacy_contacts", api: "privacyContacts", kind: kStrings, desc: "Breach notices, sub-processor changes and DPA updates (up to 10 emails)."},
		},
		id: func(vals) string { return "org" },
		read: func(ctx context.Context, c *Client, _ vals) (vals, error) {
			p, err := path(c)
			if err != nil {
				return nil, err
			}
			var r struct {
				Contacts          map[string]any `json:"contacts"`
				SupportAccess     string         `json:"supportAccess"`
				ReportingCurrency string         `json:"reportingCurrency"`
			}
			if err := c.Do(ctx, http.MethodGet, p, nil, nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			return orgContactsRow(r.Contacts, r.SupportAccess, r.ReportingCurrency), nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			p, err := path(c)
			if err != nil {
				return nil, err
			}
			var r struct {
				Contacts          map[string]any `json:"contacts"`
				SupportAccess     string         `json:"supportAccess"`
				ReportingCurrency string         `json:"reportingCurrency"`
			}
			if err := c.Do(ctx, http.MethodPatch, p, nil, orgContactsBody(v), &r); err != nil {
				return nil, err
			}
			return orgContactsRow(r.Contacts, r.SupportAccess, r.ReportingCurrency), nil
		},
	}
}
