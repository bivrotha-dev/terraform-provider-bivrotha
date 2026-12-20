package provider

import (
	"context"
	"net/http"

	"github.com/hashicorp/terraform-plugin-framework/resource"
)

// newEventPolicyResource: the per-property event policy (EV-3, EV-5, EV-13).
func newEventPolicyResource() resource.Resource {
	return &docResource{
		typ:  "event_policy",
		desc: "Event policy of one property: schema mode, PII mode, session timeout, the unknown-event and unregistered-field rules, and per-event sampling, daily budgets, schema mode and PII mode, and the PII guard: per-kind actions, your own patterns, an allow list, URL parameter stripping and subject-id handling (EV-3, EV-5, EV-13, EV-58, EV-43, EV-28, EV-65, EV-66). The edge applies it within ~30s. Destroy restores the defaults (warn, redact, no rules).",
		fields: []field{
			{tf: "property_id", api: "propertyId", required: true, replace: true, desc: "Property id."},
			{tf: "schema_mode", api: "schemaMode", def: "warn", desc: "off, warn, quarantine or reject."},
			{tf: "pii_mode", api: "piiMode", def: "redact", desc: "off, flag, redact or block. New properties start on redact."},
			{tf: "session_timeout_seconds", api: "sessionTimeoutSeconds", kind: kNumber, def: float64(1800), desc: "Inactivity in seconds that ends a session (60 to 86400, EV-22)."},
			{tf: "late_events", api: "lateEvents", kind: kJSON, def: "{}", desc: "When an old event is late and what it may trigger (EV-25), as JSON (use jsonencode): {lateAfterSeconds (60 to 86400, default 3600), action (mark or profile_only), journeysMaxAgeSeconds (60 to 34128000: replaces lateAfterSeconds), destinationsMaxAgeSeconds (60 to 34128000: events older than this are not sent to ads, crm, chat or automation destinations; null or unset = no limit)}."},
			{tf: "unknown_events", api: "unknownEvents", desc: "What to do with an event no schema covers: allow, warn, quarantine or reject. Unset follows schema_mode (EV-58)."},
			{tf: "unregistered_fields", api: "unregisteredFields", desc: "What to do with fields an event's schema does not list: allow, warn, quarantine or reject. Unset follows schema_mode (EV-58)."},
			{tf: "clock_skew", api: "clockSkew", kind: kJSON, def: "{}", desc: "How sentAt corrects occurredAt (EV-28), as JSON (use jsonencode): {correct (bool, default true), maxSeconds (60 to 2592000, default 86400)}. correct = false accepts sentAt and ignores it; past maxSeconds the event keeps its occurredAt and the receipt says skewIgnored."},
			{tf: "oversize", api: "oversize", def: "reject", desc: "What to do with a string over 4096 characters: reject (the event is refused) or truncate (the string is cut and the receipt warns, EV-43)."},
			{tf: "sensitive_items", api: "sensitiveItems", def: "keep", desc: "A sensitive word only in a field that describes an item (title, name, category, description; brand is never scanned under keep): keep (the event is stored and counted, builds no interest and stays inside your org) or quarantine (it is held back). A word in any other field always quarantines (MK-51)."},
			{tf: "sensitive_allow", api: "sensitiveAllow", kind: kStrings, desc: "Words of the sensitive-term list accepted in those item fields, lower case, at most 200 (for example kids). Free text still quarantines them (MK-51)."},
			{tf: "pii_kinds", api: "piiKinds", kind: kJSON, desc: "Per-kind action that overrides pii_mode: kind (email, phone, card, secret, ip) -> off, flag, redact or block; use jsonencode (EV-65)."},
			{tf: "pii_rules", api: "piiRules", kind: kJSON, desc: "Your own PII patterns, at most 20: a list of {name, pattern, action}; use jsonencode. name is lower case (a-z, 0-9, _), pattern is RE2 (no lookaround or backreferences; refused with invalid_pattern), action is off, flag, redact or block. A match reports as pii:<name> (EV-65)."},
			{tf: "pii_allow", api: "piiAllow", kind: kStrings, desc: "Field paths the PII guard skips, at most 200: attributes.support_email, attributes.items[].contact, context.pageUrl, eventName. * matches one segment (EV-65)."},
			{tf: "url_strip_params", api: "urlStripParams", kind: kStrings, desc: "Query and fragment parameters removed from context.pageUrl and context.referrer, at most 50, case-insensitive. Unset uses the default list (email, e-mail, token, code, key, password, auth, access_token, id_token, session); an empty list turns stripping off (EV-66)."},
			{tf: "pii_subject_ids", api: "piiSubjectIds", def: "warn", desc: "What an email-shaped subject.accountId or propertyIdScoped does: warn or block (EV-66)."},
			{tf: "rules", api: "rules", kind: kJSON, desc: "Event name (or *) -> {sampleRate 0..1, sampleBy event|subject|session, dailyBudget, onOverBudget drop|quarantine|sample, overBudgetSampleRate 0..1, schemaMode, piiMode}; use jsonencode. sampleBy subject keeps a person's events together so funnels stay whole; onOverBudget decides what happens past dailyBudget (EV-67, EV-68). schemaMode (off, warn, quarantine, reject) and piiMode (off, flag, redact, block) are that event's own and win over the property's."},
			{tf: "aspects_mode", api: "aspectsMode", def: "auto", desc: "How the fields of this property's events are read as aspects (PF-38): auto (full aspect keys, retired names and objects named after an aspect domain), explicit (only full keys and schema fields annotated x-aspect) or off (nothing, identify traits included). An event's own aspects setting in schema_settings wins."},
			{tf: "refunded_purchases", api: "refundedPurchases", def: "count", desc: "What a fully refunded or cancelled purchase counts for (EV-107): count (it stays a conversion) or exclude (experiments, funnels, attribution, lookalike seeds and outcomes, prediction labels and recommendation signals leave it out). Revenue and lifetime value are net of refunds either way."},
			{tf: "revenue_refunds_by", api: "revenueRefundsBy", def: "purchase", desc: "The period the revenue report puts a refund in (EV-106): purchase (that of its purchase) or refund (that of the refund's own date)."},
			{tf: "return_effects", api: "returnEffects", kind: kJSON, desc: "What a returned purchase undoes, by reason (MK-50), as JSON (use jsonencode): {did_not_fit|not_as_described|damaged|wrong_item|not_authentic|changed_mind|late|other: {purchased remove|keep, interest 0..1, size keep|remove|negative, boughtTogether remove|keep}}. Unset or {} uses the built-in table: the item can be recommended again, the pairs are taken back, did_not_fit counts the size against the person and changed_mind keeps half the interest."},
			{tf: "lanes", api: "lanes", kind: kJSON, desc: "Lawful-basis lanes (MK-66), at most 50, one per source; use jsonencode: a list of {source, basis (contract or legitimate_interest), purposes (analytics, measurement or security only), events (1 to 50 exact names), subjects (external or any), scope (property or group), retentionDays (1 to 395, default 180), fields}. Events of that server source with a listed name are kept for those purposes without a consent receipt, on the basis you declare as controller; never for personalization, recommendations, advertising or sharing. Changing it needs the consent permission and is audited. Unset removes every lane."},
			{tf: "security_lane", api: "securityLane", kind: kBool, def: false, desc: "Security lane (MK-99): every event of the property also carries the security purpose, so a visitor with no consent answer is kept for fraud and abuse checks; values that aspects marked security hold are readable with purpose=security only. Changing it needs the consent permission."},
			{tf: "never_sample", api: "neverSample", kind: kStrings, desc: "Event names no sampling rule applies to (EV-67), up to 200. Unset: identify, traits, group and every event with a revenue field. An empty list exempts nothing. A rule that samples a listed event is refused (never_sample_conflict)."},
		},
		id:     func(v vals) string { return sv(v, "propertyId") },
		fromID: func(id string) vals { return vals{"propertyId": id} },
		read: func(ctx context.Context, c *Client, v vals) (vals, error) {
			var r map[string]any
			pid := sv(v, "propertyId")
			if err := c.Do(ctx, http.MethodGet, "events/policy", q("propertyId", pid), nil, &r); err != nil {
				if isNotFound(err) {
					return nil, nil
				}
				return nil, err
			}
			return vals{
				"propertyId": pid, "schemaMode": r["schemaMode"], "piiMode": r["piiMode"], "sessionTimeoutSeconds": r["sessionTimeoutSeconds"], "rules": r["rules"], "clockSkew": r["clockSkew"], "lateEvents": r["lateEvents"],
				"unknownEvents": r["unknownEvents"], "unregisteredFields": r["unregisteredFields"], "oversize": r["oversize"],
				"sensitiveItems": r["sensitiveItems"], "sensitiveAllow": r["sensitiveAllow"],
				"piiKinds": r["piiKinds"], "piiRules": r["piiRules"], "piiAllow": r["piiAllow"],
				"urlStripParams": r["urlStripParams"], "piiSubjectIds": r["piiSubjectIds"], "neverSample": r["neverSample"], "aspectsMode": r["aspectsMode"],
				"refundedPurchases": r["refundedPurchases"], "revenueRefundsBy": r["revenueRefundsBy"], "returnEffects": r["returnEffects"],
				"lanes": r["lanes"], "securityLane": r["securityLane"],
			}, nil
		},
		write: func(ctx context.Context, c *Client, v vals, _ vals) (vals, error) {
			// a null rule follows schemaMode, so an unset attribute is sent as null
			body := vals{
				"schemaMode": v["schemaMode"], "piiMode": v["piiMode"], "sessionTimeoutSeconds": v["sessionTimeoutSeconds"],
				"unknownEvents": v["unknownEvents"], "unregisteredFields": v["unregisteredFields"], "oversize": v["oversize"],
				"piiSubjectIds": v["piiSubjectIds"], "sensitiveItems": v["sensitiveItems"], "aspectsMode": v["aspectsMode"],
				"refundedPurchases": v["refundedPurchases"], "revenueRefundsBy": v["revenueRefundsBy"],
				"securityLane": v["securityLane"],
			}
			// left out, these take the API defaults (no kinds, rules or allow list; the default parameter list)
			for _, k := range []string{"rules", "piiKinds", "piiRules", "piiAllow", "urlStripParams", "sensitiveAllow", "lanes", "returnEffects"} {
				if v[k] != nil {
					body[k] = v[k]
				}
			}
			// unset sends null: the default never-sample list
			body["neverSample"] = v["neverSample"]
			if v["clockSkew"] != nil {
				body["clockSkew"] = v["clockSkew"]
			}
			if v["lateEvents"] != nil {
				body["lateEvents"] = v["lateEvents"]
			}
			return nil, c.Do(ctx, http.MethodPut, "events/policy", q("propertyId", sv(v, "propertyId")), body, nil)
		},
		del: func(ctx context.Context, c *Client, v vals) error {
			return c.Do(ctx, http.MethodPut, "events/policy", q("propertyId", sv(v, "propertyId")), vals{}, nil)
		},
	}
}
