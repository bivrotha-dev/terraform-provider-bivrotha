package provider

import (
	"context"
	"net/http"
	"reflect"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func newExperimentResource() resource.Resource {
	return &docResource{
		typ:  "experiment",
		desc: "An experiment on a flag (FLG-2). Design fields change in place only while it is a draft; start and stop it with the API or dashboard.",
		fields: []field{
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property id."},
			{tf: "flag_key", api: "flagKey", required: true, replace: true, desc: "Key of the flag whose variants are compared."},
			{tf: "name", api: "name", required: true, desc: "Experiment name."},
			{tf: "primary_metric", api: "primaryMetric", required: true,
				desc: "Event name of the primary metric; conversion = did it after first exposure. " +
					"For unit item also a ready-made metric name (favorite_rate, view_to_offer_rate, views_per_day, offers_per_day, sale). " +
					"Set primary_metric_spec for any other kind of metric."},
			{tf: "primary_metric_spec", api: "primaryMetricSpec", kind: kJSON,
				desc: "JSON metric object (use jsonencode) that replaces the plain conversion of primary_metric: " +
					"{event, kind: conversion|count|sum|retention|funnel, where: [{dim, op, value}], valueAttr, " +
					"windowSecs, retention: {fromDay, toDay}, after: {event, where}}. A sum of revenue needs a where on currency."},
			{tf: "hypothesis", api: "hypothesis", def: "", desc: "What you expect and why."},
			{tf: "guardrails", api: "guardrails", kind: kJSON, def: "[]",
				desc: "JSON list of guardrails (use jsonencode): {event, max_drop_pct} for a drop in the event's rate, or " +
					"{metric: {event, kind}, direction: \"drop\"|\"rise\", maxChangePct, minExposed} for any metric " +
					"(maxChangePct 0-100 for a drop, 0-10000 for a rise; minExposed 50-1000000, default 200)."},
			{tf: "control_variant", api: "controlVariant", desc: "Control variant (default: the flag's default_variant)."},
			{tf: "baseline_rate", api: "baselineRate", kind: kNumber, def: 0.1, desc: "Expected control conversion rate, 0-1."},
			{tf: "baseline_mean", api: "baselineMean", kind: kNumber,
				desc: "Count or sum primary metric: the control's mean per person, for the sample size."},
			{tf: "baseline_sd", api: "baselineSd", kind: kNumber,
				desc: "Count or sum primary metric: the control's standard deviation per person."},
			{tf: "min_detectable_effect", api: "minDetectableEffect", kind: kNumber, def: 0.1, desc: "Relative lift to detect (0.1 = +10%)."},
			{tf: "alpha", api: "alpha", kind: kNumber, def: 0.05, desc: "Significance level."},
			{tf: "power", api: "power", kind: kNumber, def: 0.8, desc: "Statistical power."},
			{tf: "auto_rollback", api: "autoRollback", kind: kBool, def: true, desc: "Roll back when a guardrail is breached. Unit item has no guardrails: set it to false."},
			{tf: "variance_reduction", api: "varianceReduction", kind: kBool, def: true,
				desc: "Adjust conversion, count and sum metrics by what each person did before their first exposure (CUPED), when there is enough history. Draft only (AJ-84)."},
			{tf: "end_at", api: "endAt",
				desc: "Planned end (RFC 3339): the experiment is stopped and its flag switched off at this time. Must be after the start (AJ-83)."},
			{tf: "stop_at_sample_size", api: "stopAtSampleSize", kind: kBool, def: false,
				desc: "Stop and switch the flag off as soon as every arm has the planned sample (AJ-83)."},
			{tf: "analysis", api: "analysis",
				desc: "sequential (the API default for new experiments): always-valid p-value, peeking is safe; " +
					"fixed: p-value and interval are withheld until the planned sample."},
			{tf: "unit", api: "unit", desc: "What is counted: subject (default) or item (a catalog item, MK-37)."},
			{tf: "design", api: "design", desc: "Unit item: split (default; every item gets one variant) or sequential (the variants run one after the other, needs schedule)."},
			{tf: "item_key", api: "itemKey", desc: "Unit item: event attribute that carries the item id (default item_id)."},
			{tf: "exposure_event", api: "exposureEvent", desc: "Unit item: event that is one exposure of an item (default item_viewed)."},
			{tf: "metrics", api: "metrics", kind: kJSON,
				desc: "JSON list of further metrics (use jsonencode). Subject experiment: up to 10 metric objects " +
					"(same shape as primary_metric_spec), read out next to the primary, not corrected for multiple comparisons. " +
					"Unit item: up to 8, each a ready-made name or {name, event, per} with per exposure, item or item_day."},
			{tf: "item_scope", api: "itemScope", kind: kJSON, desc: "Unit item: JSON {ids} (up to 10000) or at least one of catalog, owner, category, brand; comparison names the items that show the time trend of a sequential design (use jsonencode)."},
			{tf: "schedule", api: "schedule", kind: kJSON, desc: "Sequential design: JSON list of {variant, startAt, endAt}, one period per variant of the flag, not overlapping (use jsonencode)."},
		},
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			row, err := c.findIn(ctx, "experiments", nil, "id", sv(v, "$id"))
			if row != nil && err == nil {
				reconcileMetrics(row, v)
			}
			return row, err
		},
		write: func(ctx context.Context, c *Client, v vals, prior vals) (vals, error) {
			var out vals
			body := without(v)
			// A metric object replaces the plain event name; the API takes either under primaryMetric.
			if spec, ok := body["primaryMetricSpec"]; ok {
				body["primaryMetric"] = spec
				delete(body, "primaryMetricSpec")
			}
			if prior == nil {
				err := c.Do(ctx, http.MethodPost, "experiments", nil, body, &out)
				return out, err
			}
			delete(body, "propertyId")
			delete(body, "flagKey")
			err := c.Do(ctx, http.MethodPatch, "experiments/"+sv(prior, "$id"), nil, body, &out)
			return out, err
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodDelete, "experiments/"+sv(v, "$id"), nil, nil, nil)
		},
	}
}

var nonKey = regexp.MustCompile(`[^a-z0-9_.-]`)

// metricKeyOf is the default key of a metric: its event as a slug (as the API derives it).
func metricKeyOf(event string) string {
	s := nonKey.ReplaceAllString(strings.ToLower(event), "_")
	if len(s) > 64 {
		s = s[:64]
	}
	if s == "" || s[0] < 'a' || s[0] > 'z' {
		s = "m_" + s
		if len(s) > 64 {
			s = s[:64]
		}
	}
	return s
}

func firstOf(o map[string]any, keys ...string) any {
	for _, k := range keys {
		if v, ok := o[k]; ok && v != nil {
			return v
		}
	}
	return nil
}

// canonMetric reduces a metric to what differs from the defaults, with the camelCase names, so what
// a configuration says and what the API returns compare equal: a plain conversion is its event name.
func canonMetric(m any) any {
	o, ok := m.(map[string]any)
	if !ok {
		return m
	}
	event, _ := o["event"].(string)
	out := map[string]any{"event": event}
	// name is the key of a subject metric (MK-37 calls it the name of an item metric).
	if k, ok := firstOf(o, "key", "name").(string); ok && k != metricKeyOf(event) {
		out["key"] = k
	}
	if p, ok := o["per"].(string); ok {
		out["per"] = p
	}
	if k, ok := o["kind"].(string); ok && k != "conversion" {
		out["kind"] = k
	}
	if w, ok := o["where"].([]any); ok && len(w) > 0 {
		out["where"] = w
	}
	if v := firstOf(o, "valueAttr", "value_attr"); v != nil {
		out["valueAttr"] = v
	}
	if v := firstOf(o, "windowSecs", "window_secs"); v != nil {
		out["windowSecs"] = v
	}
	if r := o["retention"]; r != nil {
		out["retention"] = r
	}
	if a, ok := o["after"].(map[string]any); ok {
		aa := map[string]any{"event": a["event"]}
		if w, ok := a["where"].([]any); ok && len(w) > 0 {
			aa["where"] = w
		}
		out["after"] = aa
	}
	if len(out) == 1 {
		return event
	}
	return out
}

// canonGuardrail: snake_case limits, direction only for a rise, a metric only when it is not the
// plain conversion of the event.
func canonGuardrail(g any) any {
	o, ok := g.(map[string]any)
	if !ok {
		return g
	}
	out := map[string]any{}
	event := o["event"]
	if mo, ok := o["metric"].(map[string]any); ok {
		event = mo["event"]
		if cm := canonMetric(mo); reflect.TypeOf(cm).Kind() == reflect.Map {
			out["metric"] = cm
		}
	}
	out["event"] = event
	if o["direction"] == "rise" {
		out["direction"] = "rise"
		out["max_change_pct"] = firstOf(o, "max_change_pct", "maxChangePct")
	} else {
		out["max_drop_pct"] = firstOf(o, "max_drop_pct", "maxDropPct", "max_change_pct", "maxChangePct")
	}
	if v := firstOf(o, "min_exposed", "minExposed"); v != nil {
		out["min_exposed"] = v
	}
	return out
}

func canonAll(x any, f func(any) any) any {
	list, ok := x.([]any)
	if !ok {
		return x
	}
	out := make([]any, len(list))
	for i, e := range list {
		out[i] = f(e)
	}
	return out
}

// reconcileMetrics keeps the configured form of a metric or guardrail list when the API's row means
// the same thing, so the defaults the API fills in (key, kind, empty where, the maxDropPct twin) are
// not drift.
func reconcileMetrics(row, want vals) {
	for _, f := range []struct {
		key   string
		canon func(any) any
	}{
		{"primaryMetricSpec", canonMetric},
		{"metrics", func(x any) any { return canonAll(x, canonMetric) }},
		{"guardrails", func(x any) any { return canonAll(x, canonGuardrail) }},
	} {
		if w, ok := want[f.key]; ok && reflect.DeepEqual(f.canon(w), f.canon(row[f.key])) {
			row[f.key] = w
		}
	}
}
