---
page_title: "bivrotha_explain_template Resource - bivrotha"
subcategory: ""
---

# bivrotha_explain_template (Resource)

The org's own explanation sentence for one code in one locale (MK-98): what a person is shown for explain=display profile reads, and as the reason text of recommendations asked with a locale. A text is at most 300 characters and may use only the {placeholders} its code allows (GET /explain-templates lists them; another one is a 422 invalid_template). Destroy restores the shipped sentence.
API: GET/PUT/DELETE `/api/v1/explain-templates`.

Import with the id `<locale>/<code>`, for example `es/rec.popular`.

## Example Usage

```terraform
resource "bivrotha_explain_template" "saved_items" {
  locale = "en"
  code   = "interest_events"
  one    = "You {verb} one {label} piece."
  other  = "You {verb} {count} {label} pieces."
}

resource "bivrotha_explain_template" "popular_es" {
  locale = "es"
  code   = "rec.popular"
  other  = "Lo más popular ahora"
}
```

## Schema

- `locale` (String, Required, forces replacement) en, es, fr, de, it, pt, nl or ja.
- `code` (String, Required, forces replacement) interest_events, interest_network, pref_stated, pref_inferred, segment_member, prediction, computed, aspect_derived, aspect_implied, aspect_affinity, or rec.<reason code> such as rec.popular.
- `other` (String, Required) The sentence; for a code that names a count, the form for every count but one.
- `one` (String) The sentence for a count of one; only for a code that names a count (interest_events, rec.interest_counted).
