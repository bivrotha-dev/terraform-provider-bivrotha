package provider

import "strings"

// AJ-32: a journey definition is stored in snake_case and accepted in either spelling; camelCase is
// canonical. The provider reads journeys with ?case=camel and compares definitions through
// journeyCamel, so a definition written in either spelling plans no change.

func camelKey(s string) string {
	parts := strings.Split(s, "_")
	for i := 1; i < len(parts); i++ {
		if parts[i] != "" {
			parts[i] = strings.ToUpper(parts[i][:1]) + parts[i][1:]
		}
	}
	return strings.Join(parts, "")
}

// camelShallow renames the keys of one object to camelCase; an explicit snake_case key wins over its
// camelCase twin, as on the server. Anything that is not an object is returned as it is.
func camelShallow(v any) any {
	m, ok := v.(map[string]any)
	if !ok {
		return v
	}
	out := make(map[string]any, len(m))
	for k, x := range m {
		if camelKey(k) == k {
			out[k] = x
		}
	}
	for k, x := range m {
		if camelKey(k) != k {
			out[camelKey(k)] = x
		}
	}
	return out
}

// journeyCamel is a journey definition with its keys in the canonical camelCase spelling. Step
// names (the keys of steps), feature condition values and where values are data and are not renamed.
func journeyCamel(def any) any {
	d, ok := camelShallow(def).(map[string]any)
	if !ok {
		return def
	}
	for _, k := range []string{"entry", "quietHours", "frequencyCap", "throttle", "goal"} {
		if x, has := d[k]; has {
			// AJ-52: a frequency cap is one entry or a list of entries
			if list, isList := x.([]any); isList {
				out := make([]any, len(list))
				for i, e := range list {
					out[i] = camelShallow(e)
				}
				d[k] = out
			} else {
				d[k] = camelShallow(x)
			}
		}
	}
	// AJ-35: exitOn entries may be {event, keyPath, anyKey}; AJ-36: the earlier spelling of the flag
	if exits, ok := d["exitOn"].([]any); ok {
		out := make([]any, len(exits))
		for i, e := range exits {
			out[i] = camelShallow(e)
		}
		d["exitOn"] = out
	}
	if v, has := d["exitOnAudienceExit"]; has {
		if _, both := d["exitWhenNotMember"]; !both {
			d["exitWhenNotMember"] = v
		}
		delete(d, "exitOnAudienceExit")
	}
	if steps, ok := d["steps"].(map[string]any); ok {
		out := make(map[string]any, len(steps))
		for name, step := range steps {
			s := camelShallow(step)
			if m, ok := s.(map[string]any); ok {
				if c, has := m["cond"]; has {
					m["cond"] = camelShallow(c)
				}
				if t, has := m["to"]; has {
					m["to"] = camelShallow(t)
				}
				// RC-92, RC-110: a send's recommend block and a lookalike send_at are objects with
				// multi-word keys (min_items, skip_if_not_personal, fallback_hour); links stays as written
				if r, has := m["recommend"]; has {
					m["recommend"] = camelShallow(r)
				}
				if a, has := m["sendAt"]; has {
					m["sendAt"] = camelShallow(a)
				}
			}
			out[name] = s
		}
		d["steps"] = out
	}
	return d
}
