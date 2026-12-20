package provider

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// Helpers shared by the config-as-code resources. Each resource is one file, resource_<name>.go, with
// the same coverage as `bivrotha apply` (sdk/cli/src/apply/kinds/); resources_gen.go lists them.

func q(kv ...string) url.Values {
	v := url.Values{}
	for i := 0; i+1 < len(kv); i += 2 {
		v.Set(kv[i], kv[i+1])
	}
	return v
}

func sv(v vals, k string) string {
	if x, ok := v[k]; ok && x != nil {
		return fmt.Sprint(x)
	}
	return ""
}

// findIn lists path and returns the row whose key field equals val. A paged answer is followed by
// its nextCursor, so a match beyond the first page is still found.
func (c *Client) findIn(ctx context.Context, path string, query url.Values, key, val string) (vals, error) {
	query = cloneQuery(query)
	for {
		var raw any
		if err := c.Do(ctx, http.MethodGet, path, query, nil, &raw); err != nil {
			if isNotFound(err) {
				return nil, nil
			}
			return nil, err
		}
		rows, _ := raw.([]any)
		next := ""
		if m, ok := raw.(map[string]any); ok {
			rows, _ = m["items"].([]any)
			next, _ = m["nextCursor"].(string)
		}
		for _, r := range rows {
			if m, ok := r.(map[string]any); ok && fmt.Sprint(m[key]) == val {
				return m, nil
			}
		}
		if next == "" {
			return nil, nil
		}
		query.Set("cursor", next)
	}
}

func cloneQuery(in url.Values) url.Values {
	out := url.Values{}
	for k, v := range in {
		out[k] = append([]string(nil), v...)
	}
	return out
}

func splitID(id string, n int) []string {
	p := strings.SplitN(id, "/", n)
	for len(p) < n {
		p = append(p, "")
	}
	return p
}

func jsonEqual(a, b any) bool {
	return fmt.Sprint(normalize(a)) == fmt.Sprint(normalize(b))
}

// without copies v minus the given keys and the internal "$id".
func without(v vals, keys ...string) vals {
	out := vals{}
	for k, x := range v {
		if k == "$id" || x == nil {
			continue
		}
		skip := false
		for _, s := range keys {
			skip = skip || k == s
		}
		if !skip {
			out[k] = x
		}
	}
	return out
}
