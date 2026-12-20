package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// Client talks to the management API exactly like `bivrotha apply` (sdk/cli/src/apply/client.ts):
// /api/v1/<path>, Bearer session token, org scope sent as both ?org= and ?orgId=.
type Client struct {
	BaseURL string
	Token   string
	Org     string
	HTTP    *http.Client

	// ConfirmEnv is sent as x-confirm-environment on writes (the API wants "prod" for prod-property flag changes).
	ConfirmEnv string
	// ApprovalID is sent as x-config-approval on writes, so an approval policy lets sensitive
	// kinds (consent, destinations, connectors, users, handoff) through (CFG-8).
	ApprovalID string

	// Lock and Source describe the config state rows the provider writes (DX-71, managed.go): whether
	// the dashboard may edit the resources, and the label (`terraform`, `pulumi`, optionally
	// `<tool>:<detail>`) shown as "managed by".
	Lock   bool
	Source string
}

// checkToken refuses a property key where a management token is expected (DX-11). The management
// API takes a bvpat_ token or an OAuth access token; a bvk_ secret key or bvp_ public key is for the
// edge. The message never holds the token.
func checkToken(token string) error {
	if strings.HasPrefix(token, "bvk_") || strings.HasPrefix(token, "bvp_") {
		return errors.New("not_a_management_token: the token is a property key (bvk_ or bvp_); use a bvpat_ management token")
	}
	return nil
}

type APIError struct {
	Method, Path string
	Status       int
	Body         string
}

func (e *APIError) Error() string {
	if e.Status == http.StatusPaymentRequired {
		var b struct{ Error, Message, FeatureName, RequiredPlan string }
		if json.Unmarshal([]byte(e.Body), &b) == nil && b.Error == "plan_upgrade_required" {
			return fmt.Sprintf("%s %s: %s needs the %s plan (plan_upgrade_required): %s", e.Method, e.Path, b.FeatureName, b.RequiredPlan, b.Message)
		}
	}
	if e.Status == http.StatusPreconditionFailed {
		return fmt.Sprintf("%s %s: changed since Terraform last read it (HTTP 412, ETag mismatch); run terraform refresh/plan and apply again", e.Method, e.Path)
	}
	return fmt.Sprintf("%s %s: HTTP %d %s", e.Method, e.Path, e.Status, strings.TrimSpace(e.Body))
}

func isNotFound(err error) bool {
	var e *APIError
	return errors.As(err, &e) && e.Status == http.StatusNotFound
}

// Do sends body as JSON (if non-nil) and decodes the response into out (if non-nil).
func (c *Client) Do(ctx context.Context, method, path string, query url.Values, body, out any) error {
	_, err := c.send(ctx, method, path, query, body, out, "")
	return err
}

// send is Do that also sends If-Match (when ifMatch is set) and returns the response headers (ETag).
func (c *Client) send(ctx context.Context, method, path string, query url.Values, body, out any, ifMatch string) (http.Header, error) {
	q := url.Values{}
	for k, v := range query {
		q[k] = v
	}
	if c.Org != "" {
		q.Set("org", c.Org)
		q.Set("orgId", c.Org)
	}
	u := strings.TrimRight(c.BaseURL, "/") + "/api/v1/" + path
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, rd)
	if err != nil {
		return nil, err
	}
	req.Header.Set("content-type", "application/json")
	if c.Token != "" {
		req.Header.Set("authorization", "Bearer "+c.Token)
	}
	if c.ConfirmEnv != "" && method != http.MethodGet {
		req.Header.Set("x-confirm-environment", c.ConfirmEnv)
	}
	if ifMatch != "" {
		req.Header.Set("if-match", ifMatch)
	}
	if c.ApprovalID != "" && method != http.MethodGet {
		req.Header.Set("x-config-approval", c.ApprovalID)
	}
	if method != http.MethodGet {
		// DX-68: the write is the apply itself, so the server does not mark the resource as edited
		// outside config (Pulumi's provider is bridged from this one and sends it too).
		req.Header.Set("x-config-apply", c.tool())
	}
	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	res, err := hc.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	data, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 300 {
		return nil, &APIError{method, path, res.StatusCode, string(data)}
	}
	if out == nil || len(bytes.TrimSpace(data)) == 0 {
		return res.Header, nil
	}
	return res.Header, json.Unmarshal(data, out)
}

// list reads a collection; routes return either a bare array or {items: [...]} (destinations).
func (c *Client) list(ctx context.Context, path string) ([]map[string]any, error) {
	var raw json.RawMessage
	if err := c.Do(ctx, http.MethodGet, path, nil, nil, &raw); err != nil {
		return nil, err
	}
	var rows []map[string]any
	if json.Unmarshal(raw, &rows) == nil {
		return rows, nil
	}
	var wrapped struct {
		Items []map[string]any `json:"items"`
	}
	err := json.Unmarshal(raw, &wrapped)
	return wrapped.Items, err
}

// find returns the row whose key equals val, or nil.
func (c *Client) find(ctx context.Context, path, key, val string) (map[string]any, error) {
	rows, err := c.list(ctx, path)
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if fmt.Sprint(r[key]) == val {
			return r, nil
		}
	}
	return nil, nil
}
