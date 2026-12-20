package provider

import (
	"context"
	"net/http"
	"net/url"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// An access token of a service account (OP-31, OP-100): minted once, kept in the state as a sensitive
// value, replaced before it expires. The token is shown once by the API, so it exists only in the state.

func serviceTokenPath(sa string) string {
	return "service-accounts/" + url.PathEscape(sa) + "/tokens"
}

// rotationDue reports whether a token with rotate_before_days set has that many days or fewer left.
func rotationDue(v, row vals, now time.Time) bool {
	days, ok := v["rotateBeforeDays"].(float64)
	if !ok || days <= 0 {
		return false
	}
	exp, err := time.Parse(time.RFC3339, sv(row, "expiresAt"))
	if err != nil {
		return false
	}
	return exp.Sub(now) <= time.Duration(days*24*float64(time.Hour))
}

func newServiceAccountTokenResource() resource.Resource {
	return &docResource{
		typ: "service_account_token",
		desc: "An access token of a service account (a CI job, an integration). The token is shown once by the API and is " +
			"kept in the state as a sensitive value. With rotate_before_days the next plan after that point replaces it: " +
			"the old token is dropped from the state but keeps working until its own expiry (at most rotate_before_days " +
			"more days), so consumers can switch over; revoke it earlier with `bivrotha service-accounts revoke-token`. " +
			"Every attribute except rotate_before_days forces replacement.",
		fields: []field{
			{tf: "service_account_id", api: "serviceAccountId", required: true, replace: true, desc: "The service account (see bivrotha service-accounts list)."},
			{tf: "name", api: "name", required: true, replace: true, desc: "Name of the token, shown in the token list and the audit log."},
			{tf: "expires_in_days", api: "expiresInDays", kind: kNumber, def: float64(90), replace: true, desc: "Days until the token expires, 1 to 365; at most the organization's maxTokenLifetimeDays."},
			{tf: "scopes", api: "scopes", kind: kStrings, replace: true, desc: "Resource scopes (<resource>:read|write, *:read or *:write). Omitted: *:write, or *:read when read_only."},
			{tf: "read_only", api: "readOnly", kind: kBool, def: false, replace: true, desc: "The token may only call GET endpoints."},
			{tf: "allowed_ips", api: "allowedIps", kind: kStrings, replace: true, desc: "IP addresses or CIDR ranges the token may be used from (at most 50); empty = anywhere. From any other address every call answers 403 ip_not_allowed."},
			{tf: "rotate_before_days", api: "rotateBeforeDays", kind: kNumber, desc: "When the token has this many days or fewer left, the next plan replaces it with a new one. Unset: the token is never replaced before it expires."},
			{tf: "token", api: "token", computed: true, sensitive: true, desc: "The token, shown once at creation."},
			{tf: "expires_at", api: "expiresAt", computed: true, desc: "When the token stops working (RFC 3339)."},
		},
		id: func(v vals) string { return sv(v, "serviceAccountId") + "/" + sv(v, "id") },
		fromID: func(id string) vals {
			p := splitID(id, 2)
			return vals{"serviceAccountId": p[0], "id": p[1]}
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			row, err := c.findIn(ctx, serviceTokenPath(sv(v, "serviceAccountId")), nil, "id", sv(v, "id"))
			if err != nil || row == nil {
				return nil, err
			}
			if rotationDue(v, row, time.Now()) {
				return nil, nil // gone from the state: the plan mints its replacement
			}
			return row, nil
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			if prior != nil {
				// only rotate_before_days can change in place: no call, the token stays what it was
				id := splitID(sv(prior, "$id"), 2)
				v["id"] = id[1]
				row := vals{"id": id[1]}
				for _, k := range []string{"token", "expiresAt"} {
					row[k] = prior[k]
				}
				return row, nil
			}
			body := vals{"orgId": c.Org, "name": v["name"]}
			for _, k := range []string{"expiresInDays", "scopes", "readOnly", "allowedIps"} {
				if v[k] != nil {
					body[k] = v[k]
				}
			}
			var out vals
			if err := c.Do(ctx, http.MethodPost, serviceTokenPath(sv(v, "serviceAccountId")), nil, body, &out); err != nil {
				return nil, err
			}
			v["id"] = out["id"]
			return out, nil
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			id := splitID(sv(v, "$id"), 2)
			return c.Do(ctx, http.MethodDelete, serviceTokenPath(id[0])+"/"+url.PathEscape(id[1]), nil, nil, nil)
		},
	}
}
